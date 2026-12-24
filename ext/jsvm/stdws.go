package jsvm

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// The client side of WebSocket (std/internal/websocket.js), over the client $http.send uses, so an extension's network
// rules apply. A socket belongs to the call that opened it and closes when that call ends; one opened at a file's top
// level is open until the app's VM closes.

const (
	wsMaxOpen   = 256 // sockets an app and its workers have open at once
	wsHandshake = 30 * time.Second
)

type wsHandle struct {
	conn   atomic.Pointer[websocket.Conn]
	ctx    context.Context
	cancel context.CancelCauseFunc
	client *http.Client
	max    int64
	closed func()
}

type wsMessage struct {
	Text   bool
	Data   []byte
	Closed bool
	Clean  bool
	Code   int
	Reason string
}

// onEnd runs f when the running call ends: its caller has its result, or stopped waiting for it. Outside a call (a
// file's top level) it never does; what f ends must end with vm.base too. The function it returns takes f back.
func (vm *VM) onEnd(f func()) (forget func()) {
	o := vm.cur
	if o == nil {
		return func() {}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ended {
		background("end", f)
		return func() {}
	}
	p := &f
	o.ends = append(o.ends, p)
	return func() {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.ends = slices.DeleteFunc(o.ends, func(x *func()) bool { return x == p })
	}
}

// end runs what onEnd was given.
func (o *owner) end() {
	o.mu.Lock()
	ends := o.ends
	o.ends, o.ended = nil, true
	o.mu.Unlock()
	for _, f := range ends {
		(*f)()
	}
}

var errSocketOver = errors.New("the call that opened the WebSocket ended")

func wsNew(c *call) (any, error) {
	vm := c.vm
	if !takeOne(&vm.inUse.sockets, wsMaxOpen) {
		return nil, errors.New("too many WebSockets open (256)")
	}
	h := &wsHandle{client: vm.httpClient(), max: max(vm.cfg.MemoryLimit/2, 1<<20)}
	h.ctx, h.cancel = context.WithCancelCause(vm.base)
	forget := vm.onEnd(func() {
		background("WebSocket", func() { // the other side may take its time to agree
			h.close(websocket.StatusGoingAway, "")
			h.cancel(errSocketOver)
		})
	})
	h.closed = sync.OnceFunc(func() { vm.inUse.sockets.Add(-1); forget() })
	context.AfterFunc(h.ctx, h.closed)
	return h, nil
}

func (h *wsHandle) close(code websocket.StatusCode, reason string) {
	conn := h.conn.Load()
	if conn == nil {
		h.cancel(errors.New("the WebSocket was closed before the connection was established"))
		return
	}
	_ = conn.Close(code, reason) // waits up to 5 s for the other side's
}

// wsDial connects; the chosen protocol comes back. A header list is Node's (undici's) extension.
func wsDial(h *wsHandle, url string, protocols, headers []string) (string, error) {
	ctx, cancel := context.WithTimeout(h.ctx, wsHandshake)
	defer cancel()
	hs := http.Header{}
	for i := 0; i+1 < len(headers); i += 2 {
		hs.Add(headers[i], latin1Bytes(headers[i+1]))
	}
	client := *h.client
	client.Timeout = 0 // it would end the connection, not only the handshake
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: &client, HTTPHeader: hs, Subprotocols: protocols})
	if err != nil {
		h.cancel(err)
		return "", err
	}
	conn.SetReadLimit(h.max)
	h.conn.Store(conn)
	context.AfterFunc(h.ctx, func() { _ = conn.CloseNow() })
	return conn.Subprotocol(), nil
}

// wsRead waits for the next message, or the connection's end.
func wsRead(h *wsHandle) *wsMessage {
	kind, b, err := h.conn.Load().Read(h.ctx)
	if err == nil {
		return &wsMessage{Text: kind == websocket.MessageText, Data: b}
	}
	h.cancel(err)
	if e, ok := errors.AsType[websocket.CloseError](err); ok {
		return &wsMessage{Closed: true, Clean: true, Code: int(e.Code), Reason: e.Reason}
	}
	code := 1006
	if strings.Contains(err.Error(), "read limited") {
		code = 1009
	}
	return &wsMessage{Closed: true, Code: code, Reason: err.Error()}
}

func init() {
	stdNatives["wsNew"] = wsNew
	stdFuncs["wsDial"] = wsDial
	stdFuncs["wsRead"] = wsRead
	stdFuncs["wsWrite"] = func(h *wsHandle, text bool, b []byte) error {
		kind := websocket.MessageBinary
		if text {
			kind = websocket.MessageText
		}
		return h.conn.Load().Write(h.ctx, kind, b)
	}
	stdFuncs["wsClose"] = func(h *wsHandle, code int, reason string) { h.close(websocket.StatusCode(code), reason) }
}
