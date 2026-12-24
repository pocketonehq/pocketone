package jsvm

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/andybalholm/brotli"
)

// The network side of fetch and Node's http.request (std/internal/fetch.js, std/http.js). Requests go through the
// client $http.send uses, so an extension's network rules apply (the sandbox's). The client's timeout bounds the wait
// for the response's headers and then each wait for data, not the whole transfer: a stream may take longer.

// fetchCall is one request, and then its response. JS holds a *fetchHandle; when it's collected with the body unread,
// the request ends.
type fetchCall struct {
	req     *http.Request
	client  http.Client
	timeout time.Duration
	ctx     context.Context
	cancel  context.CancelCauseFunc
	pw      *io.PipeWriter // a streamed request body
	res     *http.Response
	body    io.ReadCloser
	open    *atomic.Int64 // the app's open responses
	raw     bool          // leave a compressed body as it is
}

type fetchHandle struct{ c *fetchCall }

// latin1Bytes: a header value's characters are bytes, up to U+00FF.
func latin1Bytes(s string) string {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		b = append(b, byte(r))
	}
	return string(b)
}

type fetchResult struct {
	Status     int
	StatusText string
	URL        string
	Headers    []string // name, value, ...
	Redirected bool
	HasBody    bool
	Proto      string
}

const (
	fetchChunk   = 64 << 10
	fetchMaxOpen = 512 // responses an app and its workers have open at once: with a body not read to its end
)

var errFetchIdle = errors.New("the server sent nothing for too long")

// fetchNew makes a request: (method, url, headers, body, redirect, raw). body is null, bytes, a form, or true for one
// that fetchWrite streams.
func fetchNew(c *call) (any, error) {
	vm := c.vm
	call := &fetchCall{client: *vm.httpClient(), raw: c.truthy(5), open: &vm.inUse.responses}
	call.timeout, call.client.Timeout = call.client.Timeout, 0
	var body io.Reader
	size := int64(-1)
	var again func() (io.ReadCloser, error)
	if form, err := c.form(3); err == nil {
		body, size, again = form.open(), form.size(), func() (io.ReadCloser, error) { return form.open(), nil }
	} else if b, free, err := c.view(3); err == nil {
		body = bytes.NewReader(bytes.Clone(b)) // NewRequest knows its size
		free()
	} else if c.truthy(3) {
		pr, pw := io.Pipe()
		body, call.pw = pr, pw
	}
	req, err := http.NewRequest(c.str(0), c.str(1), body)
	if err != nil {
		return nil, err
	}
	if size >= 0 {
		req.ContentLength, req.GetBody = size, again
	}
	headers, err := vm.fromJS(c.args[2], stringsType)
	if err != nil {
		return nil, err
	}
	hs := headers.Interface().([]string)
	for i := 0; i+1 < len(hs); i += 2 {
		switch strings.ToLower(hs[i]) {
		case "host":
			req.Host = hs[i+1]
		case "content-length":
			if n, err := strconv.ParseInt(hs[i+1], 10, 64); err == nil && call.pw != nil {
				req.ContentLength = n
			}
		case "transfer-encoding", "connection":
		default:
			req.Header.Add(hs[i], latin1Bytes(hs[i+1]))
		}
	}
	if len(req.Header.Values("User-Agent")) == 0 {
		req.Header.Set("User-Agent", "PocketOne")
	}
	redirect := c.str(4)
	next := call.client.CheckRedirect
	call.client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if redirect == "manual" {
			return http.ErrUseLastResponse
		}
		if redirect == "error" {
			return errors.New("unexpected redirect")
		}
		if len(via) > 20 {
			return errors.New("redirect count exceeded")
		}
		if next != nil {
			return next(r, via)
		}
		return nil
	}
	call.ctx, call.cancel = context.WithCancelCause(vm.base)
	call.req = req.WithContext(call.ctx)
	h := &fetchHandle{call}
	runtime.AddCleanup(h, func(c *fetchCall) { c.end(errors.New("the response was dropped")) }, call)
	return h, nil
}

func (c *fetchCall) end(why error) {
	c.cancel(why)
	if c.pw != nil {
		_ = c.pw.CloseWithError(why)
	}
}

// during runs f, which ends when ctx does (the JS call was given up) or the client's timeout passes.
func (c *fetchCall) during(ctx context.Context, f func() error) error {
	defer context.AfterFunc(ctx, func() { c.end(context.Cause(ctx)) })()
	if c.timeout > 0 {
		t := time.AfterFunc(c.timeout, func() { c.end(fmt.Errorf("%w (%s)", errFetchIdle, c.timeout)) })
		defer t.Stop()
	}
	err := f()
	if err != nil && c.ctx.Err() != nil {
		return context.Cause(c.ctx)
	}
	return err
}

// fetchSend sends the request and waits for the response's headers.
func fetchSend(ctx context.Context, h *fetchHandle) (*fetchResult, error) {
	c := h.c
	var res *http.Response
	err := c.during(ctx, func() (err error) {
		res, err = c.client.Do(c.req)
		return err
	})
	runtime.KeepAlive(h)
	if err != nil {
		c.end(err)
		return nil, err
	}
	c.res, c.body = res, res.Body
	if !c.raw {
		if err := c.decode(); err != nil {
			c.end(err)
			return nil, err
		}
	}
	out := &fetchResult{Status: res.StatusCode, URL: res.Request.URL.String(), Proto: res.Proto}
	_, out.StatusText, _ = strings.Cut(res.Status, " ")
	out.Redirected = res.Request != c.req
	names := make([]string, 0, len(res.Header))
	for k := range res.Header {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, k := range names {
		for _, v := range res.Header[k] {
			out.Headers = append(out.Headers, k, v)
		}
	}
	noBody := c.req.Method == http.MethodHead || res.StatusCode == 204 || res.StatusCode == 205 || res.StatusCode == 304 || res.StatusCode == 101
	if out.HasBody = !noBody; noBody {
		_ = res.Body.Close()
		c.cancel(nil)
	} else if !takeOne(c.open, fetchMaxOpen) {
		err := fmt.Errorf("too many responses open (%d): read each one's body, or cancel it", fetchMaxOpen)
		_ = res.Body.Close()
		c.end(err)
		return nil, err
	} else {
		context.AfterFunc(c.ctx, func() { c.open.Add(-1) }) // at the body's end, or when it is given up
	}
	return out, nil
}

// decode undoes the encodings a request asked for itself (Go undoes the gzip it asks for).
func (c *fetchCall) decode() error {
	if c.req.Method == http.MethodHead || c.res.ContentLength == 0 {
		return nil
	}
	codings := strings.Split(strings.ToLower(strings.Join(c.res.Header.Values("Content-Encoding"), ",")), ",")
	for _, coding := range slices.Backward(codings) {
		src := c.body
		var r io.Reader
		switch strings.TrimSpace(coding) {
		case "gzip", "x-gzip":
			r = &lazyReader{open: func() (io.Reader, error) { return gzip.NewReader(src) }}
		case "deflate": // zlib's format, but some servers send the bare one
			r = &lazyReader{open: func() (io.Reader, error) {
				b := newPeeker(src)
				if first, err := b.peek(); err == nil && first&0x0f == 8 {
					return zlib.NewReader(b)
				}
				return flate.NewReader(b), nil
			}}
		case "br":
			r = brotli.NewReader(src)
		case "", "identity":
			continue
		default:
			return nil // unknown: the app gets it as sent
		}
		c.body = struct {
			io.Reader
			io.Closer
		}{r, src}
	}
	return nil
}

// lazyReader opens its reader at the first Read: the decoders read their header when made.
type lazyReader struct {
	open func() (io.Reader, error)
	r    io.Reader
}

func (l *lazyReader) Read(b []byte) (int, error) {
	if l.r == nil {
		r, err := l.open()
		if err != nil {
			return 0, err
		}
		l.r = r
	}
	return l.r.Read(b)
}

type peeker struct {
	io.Reader
	first []byte
}

func newPeeker(r io.Reader) *peeker { return &peeker{Reader: r} }
func (p *peeker) peek() (byte, error) {
	b := make([]byte, 1)
	n, err := io.ReadFull(p.Reader, b)
	p.first = b[:n]
	if err != nil {
		return 0, err
	}
	return b[0], nil
}
func (p *peeker) Read(b []byte) (int, error) {
	if len(p.first) > 0 && len(b) > 0 {
		n := copy(b, p.first)
		p.first = p.first[n:]
		return n, nil
	}
	return p.Reader.Read(b)
}

// fetchRead is the next piece of the body, nil at its end.
func fetchRead(ctx context.Context, h *fetchHandle) ([]byte, error) {
	c := h.c
	buf := make([]byte, fetchChunk)
	var n int
	err := c.during(ctx, func() (err error) {
		for n == 0 && err == nil {
			n, err = c.body.Read(buf)
		}
		return err
	})
	runtime.KeepAlive(h)
	if n > 0 {
		if n < fetchChunk/2 {
			return bytes.Clone(buf[:n]), nil
		}
		return buf[:n], nil // a read error comes back with the next read
	}
	if err == io.EOF {
		_ = c.body.Close()
		c.cancel(nil)
		return nil, nil
	}
	c.end(err)
	return nil, err
}

// fetchWrite sends a piece of a streamed request body, or its end (last).
func fetchWrite(ctx context.Context, h *fetchHandle, b []byte, last bool) error {
	c := h.c
	defer runtime.KeepAlive(h)
	if last {
		return c.pw.Close()
	}
	defer context.AfterFunc(ctx, func() { c.end(context.Cause(ctx)) })()
	_, err := c.pw.Write(b)
	if errors.Is(err, io.ErrClosedPipe) {
		return nil // the server answered without reading the rest
	}
	return err
}

func init() {
	stdNatives["fetchNew"] = fetchNew
	stdNatives["fetchEnd"] = func(c *call) (any, error) { // (handle, reason)
		v, ok := c.goValue(0)
		if !ok {
			return nil, errors.New("not a request")
		}
		why := c.str(1)
		if why == "" {
			why = "the request was cancelled"
		}
		v.Interface().(*fetchHandle).c.end(errors.New(why))
		return nil, nil
	}
	stdFuncs["fetchSend"] = fetchSend
	stdFuncs["fetchRead"] = fetchRead
	stdFuncs["fetchWrite"] = fetchWrite
}
