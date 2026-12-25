package jsvm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// wsServer echoes what it gets; "close" makes it close with a code, "drop" makes it leave. closed gets the code each
// connection ended with.
func wsServer(t *testing.T) (url string, closed chan websocket.StatusCode) {
	closed = make(chan websocket.StatusCode, 16)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"b"}})
		if err != nil {
			return
		}
		defer c.CloseNow()
		if h := r.Header.Get("X-Hello"); h != "" {
			_ = c.Write(r.Context(), websocket.MessageText, []byte(h))
		}
		for {
			kind, b, err := c.Read(context.Background())
			if err != nil {
				closed <- websocket.CloseStatus(err)
				return
			}
			switch string(b) {
			case "close":
				_ = c.Close(4001, "server says so")
				return
			case "drop":
				return
			}
			_ = c.Write(context.Background(), kind, b)
		}
	}))
	t.Cleanup(s.Close)
	return "ws" + strings.TrimPrefix(s.URL, "http"), closed
}

func TestWebSocket(t *testing.T) {
	url, closed := wsServer(t)
	vm, lines := nodeVM(t, t.TempDir())
	runFinished(t, vm, `const url = "`+url+`"
	const next = (ws, type) => new Promise((r) => ws.addEventListener(type, r, { once: true }))
	globalThis.__finished = (async () => {
		let ws = new WebSocket(url, ["a", "b"])
		__print([ws.readyState, ws.binaryType, ws.url.startsWith("ws://127")].join(" "))
		try { ws.send("x") } catch (e) { __print(e.name) }
		await next(ws, "open")
		__print([ws.readyState, ws.protocol, WebSocket.OPEN].join(" "))
		ws.send("héllo")
		__print((await next(ws, "message")).data)
		ws.binaryType = "arraybuffer"
		ws.send(new Uint8Array([1, 2, 3]).subarray(1))
		__print(String(new Uint8Array((await next(ws, "message")).data)))
		ws.binaryType = "blob"
		ws.send(new Blob(["blob"]))
		__print(await (await next(ws, "message")).data.text() + ws.bufferedAmount)
		const over = next(ws, "close")
		ws.send("last"); ws.close(3001, "bye")
		let e = await over
		__print([e.code, e.reason, e.wasClean, ws.readyState].join(" "))
		ws = new WebSocket(url); const got = []
		ws.onerror = (e) => got.push(e.type)
		ws.onopen = () => ws.send("close")
		e = await next(ws, "close"); __print([e.code, e.reason, e.wasClean, got].join(" "))
		ws = new WebSocket(url); ws.onerror = (e) => got.push(e.type, e.error instanceof Error); ws.onopen = () => ws.send("drop")
		e = await next(ws, "close"); __print([e.code, e.wasClean, got].join(" "))
		ws = new WebSocket("ws://127.0.0.1:1"); const failed = next(ws, "error")
		e = await next(ws, "close"); __print([e.code, (await failed).type].join(" "))
		ws = new WebSocket(url, { headers: { "X-Hello": "hi" } })
		__print((await next(ws, "message")).data); ws.close()
		ws = new WebSocket(url); ws.close(); e = await next(ws, "close"); __print(String(e.code))
		for (const f of [() => new WebSocket("ftp://x"), () => new WebSocket(url, ["a", "a"]), () => ws.close(5)]) try { f(); __print("ran") } catch (e) { __print(e.name) }
	})()`)
	want := []string{"0 blob true", "InvalidStateError", "1 b 1", "héllo", "2,3", "blob0", "3001 bye true 3", "4001 server says so true ", "1006 false error,true", "1006 error", "hi", "1006", "SyntaxError", "SyntaxError", "InvalidAccessError"}
	if got := strings.Join(*lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
	if code := <-closed; code != 3001 {
		t.Errorf("the server got %d", code)
	}
}

// A WebSocket opened in a call closes when the call returns; one opened at the top level stays until the VM closes.
func TestWebSocketEndsWithItsCall(t *testing.T) {
	url, closed := wsServer(t)
	vm, _ := nodeVM(t, t.TempDir())
	runFinished(t, vm, `const open = () => new Promise((r) => { const ws = new WebSocket("`+url+`"); ws.onopen = () => r(ws) })
		globalThis.hook = async () => { const ws = await open(); ws.send("x"); await new Promise((r) => { ws.onmessage = r }) }
		globalThis.__finished = open().then((ws) => { globalThis.top = ws })`)
	var hook *jsRef
	if err := vm.Do(func() { hook = vm.globalRef("hook") }); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.CallRef(hook, nil, reflect.TypeFor[func()]()); err != nil {
		t.Fatal(err)
	}
	wait := func(what string, want websocket.StatusCode) {
		t.Helper()
		select {
		case code := <-closed:
			if code != want {
				t.Errorf("%s: closed with %d", what, code)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: still open", what)
		}
	}
	wait("the call's", websocket.StatusGoingAway)
	select {
	case <-closed:
		t.Fatal("the top level's closed too")
	case <-time.After(50 * time.Millisecond):
	}
	vm.Close()
	wait("the top level's", -1)
}

// A WebSocket stays open and keeps getting messages long past every time limit: each message is a task of its own.
func TestWebSocketOutlastsTimeLimits(t *testing.T) {
	url, _ := wsServer(t)
	vm, lines := nodeVMWith(t, t.TempDir(), VMConfig{TaskBudget: 100 * time.Millisecond, TaskWall: 200 * time.Millisecond, AwaitLimit: 300 * time.Millisecond, WaitTimeout: 300 * time.Millisecond})
	runFinished(t, vm, `let n = 0, closed = 0
	const ws = new WebSocket("`+url+`")
	ws.onopen = () => setInterval(() => ws.send("tick"), 50)
	ws.onmessage = () => { n++; const end = Date.now() + 10; while (Date.now() < end) {} }
	ws.onclose = () => closed++
	globalThis.__finished = new Promise((r) => setTimeout(r, 2000)).then(() => __print([n > 20, closed].join()))`)
	if got := strings.Join(*lines, "|"); got != "true,0" {
		t.Errorf("got %s", got)
	}
}

// A listener stopped by the time limit loses its message; the ones after it still arrive.
func TestWebSocketAfterAStoppedListener(t *testing.T) {
	url, _ := wsServer(t)
	vm, lines := nodeVMWith(t, t.TempDir(), VMConfig{TaskBudget: 100 * time.Millisecond})
	runFinished(t, vm, `let n = 0
	const ws = new WebSocket("`+url+`")
	ws.addEventListener("open", () => { setInterval(() => ws.send("tick"), 50); for (;;) {} })
	ws.onmessage = () => { if (++n === 3) for (;;) {} }
	globalThis.__finished = new Promise((r) => setTimeout(r, 1500)).then(() => __print([n > 5, ws.readyState].join()))`)
	if got := strings.Join(*lines, "|"); got != "true,1" {
		t.Errorf("got %s", got)
	}
}
