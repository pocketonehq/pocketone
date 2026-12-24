package jsvm

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	// A record held by JS keeps its field data alive: charge it.
	RegisterSizer(reflect.TypeOf(&core.Record{}), func(v reflect.Value) int64 {
		r := v.Interface().(*core.Record)
		if r == nil || r.Collection() == nil {
			return 0
		}
		n := int64(512)
		for k, val := range r.FieldsData() {
			n += 64 + int64(len(k))
			if s, ok := val.(string); ok {
				n += int64(len(s))
			}
		}
		return n
	})
}

var appType = reflect.TypeOf((*core.App)(nil)).Elem()

// PBBlocking says which Go objects have methods that may wait (I/O): an app, DB queries, forms, mail, files in storage
// (S3) and commands. The engine asks it each time JS looks up a method, and marks the method of such an object as
// blocking: other JS runs during the call.
//
// It sets the same mark as js.Blocking, which wraps a function we add to JS ourselves ($kv.get). A method can't be
// wrapped that way: JS gets the whole object, and PocketBase makes many of them while a hook runs (e.app, a
// transaction's app, a query). So this goes by the object's type alone: every method of an app counts, the quick ones
// too, and one PocketBase adds later is covered without a change here. Two kinds of methods go by their name instead:
// a hook event's next() (isNext) and those that read a request's body (readsBody).
func PBBlocking(recv reflect.Type) bool {
	if recv.Implements(appType) {
		return true
	}
	n := recv.String()
	return strings.HasPrefix(n, "*dbx.") || strings.HasPrefix(n, "*forms.") || strings.HasPrefix(n, "*mailer.") ||
		n == "*filesystem.System" || n == "*exec.Cmd"
}

// PBShared: the app and its DB handles are alive no matter what JS holds.
func PBShared(t reflect.Type) bool {
	if t.Implements(appType) {
		return true
	}
	n := t.String()
	return strings.HasPrefix(n, "*dbx.") || strings.HasPrefix(n, "*sql.") || strings.HasPrefix(n, "*sync.") || strings.Contains(n, "context.")
}

// bodyReaders are the methods of a request event and of its http.Request that read the request's body, which takes as
// long as the client takes to send it.
var bodyReaders = map[string]bool{
	"requestInfo": true, "bindBody": true, "findUploadedFiles": true,
	"parseForm": true, "parseMultipartForm": true, "formValue": true, "postFormValue": true, "formFile": true,
}

// readsBody reports whether method key of recv may wait for a client that is still sending its request.
func readsBody(recv reflect.Value, key string) bool {
	if key == "read" {
		_, ok := recv.Interface().(io.Reader)
		return ok
	}
	if !bodyReaders[key] {
		return false
	}
	r, ok := recv.Interface().(*http.Request)
	if !ok {
		d := deref(recv)
		if d.Kind() != reflect.Struct {
			return false
		}
		f := d.FieldByName("Request") // a request event's, embedded in most others
		if !f.IsValid() || !f.CanInterface() {
			return false
		}
		r, ok = f.Interface().(*http.Request)
	}
	return ok && r != nil && r.ContentLength != 0 // no body: nothing to wait for
}

// readAll reads up to limit bytes of r. Called from JS, it lets other JS run meanwhile, since r may be a request's body
// or a file; called by an `.async` call, it is on a goroutine of its own, without the turn.
func (vm *VM) readAll(r io.Reader, limit int) (b []byte, err error) {
	read := func() []reflect.Value {
		b, err = io.ReadAll(io.LimitReader(r, int64(limit)))
		return nil
	}
	if !vm.onLoop() {
		read()
		return b, err
	}
	if _, e := vm.aside(false, read); e != nil {
		return nil, e
	}
	return b, err
}

type errString string

func (e errString) Error() string { return string(e) }

var errType = reflect.TypeOf((*error)(nil)).Elem()

// runHandler calls a JS handler with a Go event and waits for it (and its promise). While the synchronous part
// runs, $app is the event's app (the transaction's app inside a transaction), as in plugins/jsvm. It still is after an
// await, until the handler is done.
func (vm *VM) runHandler(h *jsRef, app core.App, args ...any) error {
	var ch chan settled
	var imm *settled
	ctx := requestContext(args) // now: once the handler runs, the event may change under e.next.async()
	var inHandler *handlerApp
	defer func() {
		if inHandler != nil {
			inHandler.over.Store(true)
		}
	}()
	o := &owner{}
	on, goid := vm.whereAmI()
	if on {
		o = vm.cur // a hook fired by a sync Go call from JS belongs to the call that made it
	} else {
		defer o.end()
		if ctx != nil {
			defer vm.endRequest(o)
		}
	}
	derr := vm.do(on, goid, func() {
		vm.cur = o
		if vm.OnTask != nil {
			done, err := vm.OnTask()
			if err != nil {
				imm = &settled{err: err}
				return
			}
			defer done()
		}
		appV, err := vm.toJS(reflect.ValueOf(app))
		if err != nil {
			imm = &settled{err: err}
			return
		}
		in := make([]reflect.Value, len(args))
		for i, a := range args {
			in[i] = reflect.ValueOf(a)
		}
		var s settled
		var wait chan settled
		inHandler = vm.withApp(app, appV, func() { s, wait = vm.callHere(h.v, in, anyType) })
		if wait != nil {
			ch = wait
		} else {
			imm = &s
		}
	})
	if derr != nil {
		o.giveUp(derr)
		return derr
	}
	var s settled
	switch {
	case imm != nil:
		s = *imm
	case on:
		s = vm.waitSettled(ch)
	default:
		s = vm.awaitSettled(ch, o, ctx)
	}
	if s.err != nil {
		return s.err
	}
	if rv, ok := s.val.(reflect.Value); ok {
		return asError(rv)
	}
	return nil
}

var httpRequestType = reflect.TypeOf((*http.Request)(nil))

// requestContext is the context of the HTTP request an event serves (a route's or a request hook's event: a
// *core.RequestEvent or an event embedding one), nil for other events. A handler stops when it ends.
func requestContext(args []any) context.Context {
	for _, a := range args {
		v := reflect.ValueOf(a)
		if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
			continue
		}
		f := v.Elem().FieldByName("Request")
		if f.IsValid() && f.Type() == httpRequestType && !f.IsNil() {
			return f.Interface().(*http.Request).Context()
		}
	}
	return nil
}
