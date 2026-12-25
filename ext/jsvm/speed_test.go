package jsvm

import (
	_ "embed"
	"fmt"
	"testing"
	"time"

	"github.com/dop251/goja"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	pbjsvm "ganigeorgiev.com/pocketbase/pocketbase/plugins/jsvm"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// Single-threaded speed of the engine by piece, next to goja: no HTTP, no database, no other goroutines.
//
//	go test -run '^$' -bench 'Speed' -benchtime 60ms -count 5 .

//go:embed testdata/speed/cases.js
var speedJS string

var speedCases = []string{"json-parse", "json-stringify", "object-build", "object-walk", "object-keys", "array-methods",
	"string-build", "string-methods", "number-int", "number-float", "function-calls"}

func BenchmarkSpeed(b *testing.B) {
	for _, name := range speedCases {
		for _, n := range []int{1, 500} {
			prep := fmt.Sprintf("__prepare(%q, %d)", name, n)
			b.Run(fmt.Sprintf("%s/n=%d/engine=quickjs", name, n), func(b *testing.B) { benchQuickJS(b, nil, speedJS, prep) })
			b.Run(fmt.Sprintf("%s/n=%d/engine=goja", name, n), func(b *testing.B) { benchGoja(b, nil, speedJS, prep) })
		}
	}
}

func benchQuickJS(b *testing.B, globals map[string]any, srcs ...string) {
	vm := newVM(b, VMConfig{MemoryLimit: 512 << 20, TaskBudget: 10 * time.Minute})
	for k, v := range globals {
		if err := vm.Set(k, v); err != nil {
			b.Fatal(err)
		}
	}
	for _, s := range srcs {
		evalOK(b, vm, s)
	}
	b.ResetTimer()
	evalOK(b, vm, fmt.Sprintf("__loop(%d)", b.N))
}

func benchGoja(b *testing.B, globals map[string]any, srcs ...string) {
	rt := goja.New()
	rt.SetFieldNameMapper(pbjsvm.FieldMapper{})
	for k, v := range globals {
		if err := rt.Set(k, v); err != nil {
			b.Fatal(err)
		}
	}
	for _, s := range srcs {
		if _, err := rt.RunString(s); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	if _, err := rt.RunString(fmt.Sprintf("__loop(%d)", b.N)); err != nil {
		b.Fatal(err)
	}
}

// BenchmarkSpeedBridge is moving values between Go and JS.
func BenchmarkSpeedBridge(b *testing.B) {
	app, err := tests.NewTestApp()
	if err != nil {
		b.Fatal(err)
	}
	defer app.Cleanup()
	rec, err := app.FindFirstRecordByFilter("demo1", "id != ''")
	if err != nil {
		b.Fatal(err)
	}
	body := func(n int) any {
		list := make([]any, n)
		for i := range list {
			list[i] = map[string]any{"id": fmt.Sprint("rec", i), "title": "Post", "views": float64(i), "meta": map[string]any{"lang": "en"}}
		}
		return map[string]any{"items": list}
	}
	var sunk any
	for _, n := range []int{1, 500} {
		list := make([]*core.Record, n)
		for i := range list {
			list[i] = rec.Fresh()
		}
		globals := map[string]any{
			"N": n, "record": rec, "records": list,
			"body": func() any { return body(n) },
			"take": func(v any) { sunk = v },
			"noop": func() {},
			"echo": func(s string) string { return s },
		}
		for _, c := range []struct{ name, js string }{
			{"go-call", `() => { for (let i = 0; i < N; i++) noop() }`},
			{"go-string", `() => { for (let i = 0; i < N; i++) echo("hello there") }`},
			{"record-get", `() => { for (let i = 0; i < N; i++) record.get("text") }`},
			{"records-stringify", `() => JSON.stringify(records).length`},
			{"records-walk", `() => { let s = 0; for (let i = 0; i < N; i++) s += records[i].id.length; return s }`},
			{"records-keep", `() => { const a = []; for (let i = 0; i < N; i++) a.push(records[i]); return a.length }`},
			{"body-walk", `() => { let s = 0; for (const r of body().items) s += r.views + r.title.length; return s }`},
			{"result-to-go", `(() => { const data = makeRecords(N); return () => take(data) })()`},
		} {
			prep := "__run = " + c.js
			b.Run(fmt.Sprintf("%s/n=%d/engine=quickjs", c.name, n), func(b *testing.B) { benchQuickJS(b, globals, speedJS, prep) })
			b.Run(fmt.Sprintf("%s/n=%d/engine=goja", c.name, n), func(b *testing.B) { benchGoja(b, globals, speedJS, prep) })
		}
	}
	_ = sunk
}
