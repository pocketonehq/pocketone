package jsvm

import (
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dop251/goja"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	pbjsvm "ganigeorgiev.com/pocketbase/pocketbase/plugins/jsvm"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// A download hook written for PocketBase's own engine reaches the response through e.requestEvent; one written for this
// engine through e.response. Both set a header on the same download.
func TestFileDownloadRequestEvent(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	files := core.NewBaseCollection("public_files")
	files.Fields.Add(&core.FileField{Name: "doc", MaxSelect: 1, MaxSize: 1 << 20})
	if err := app.Save(files); err != nil {
		t.Fatal(err)
	}
	f, err := filesystem.NewFileFromBytes([]byte("hello file"), "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(files)
	rec.Set("doc", f)
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"pb_hooks/files.pb.js": `
		onFileDownloadRequest((event) => {
			event.requestEvent.response.header().set("X-Embedded", event.requestEvent.request.method)
			event.response.header().set("X-Promoted", event.request.method)
			return event.next()
		}, "public_files")
	`})
	if err := Register(app, Config{HooksDir: filepath.Join(dir, "pb_hooks"), TypesDir: dir}); err != nil {
		t.Fatal(err)
	}
	h := serve(t, app)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/api/files/public_files/"+rec.Id+"/"+rec.GetString("doc"), nil))
	if res.Code != 200 || res.Body.String() != "hello file" {
		t.Fatalf("download: %d %s", res.Code, res.Body)
	}
	for _, name := range []string{"X-Embedded", "X-Promoted"} {
		if got := res.Header().Get(name); got != "GET" {
			t.Errorf("%s: got %q, want GET", name, got)
		}
	}
}

// hookEvents is the event type of every hook of core.App (*core.FileDownloadRequestEvent, ...).
func hookEvents(t *testing.T) []reflect.Type {
	t.Helper()
	appType := reflect.TypeOf((*core.App)(nil)).Elem()
	seen := map[reflect.Type]bool{}
	var out []reflect.Type
	for i := 0; i < appType.NumMethod(); i++ {
		m := appType.Method(i)
		if !strings.HasPrefix(m.Name, "On") || m.Type.NumOut() != 1 {
			continue
		}
		bind, ok := m.Type.Out(0).MethodByName("BindFunc") // BindFunc(func(event) error) string
		if !ok {
			t.Fatalf("%s: no BindFunc", m.Name)
		}
		fn := bind.Type.In(bind.Type.NumIn() - 1)
		if fn.Kind() != reflect.Func {
			t.Fatalf("%s: BindFunc takes %s", m.Name, fn)
		}
		if ev := fn.In(0); !seen[ev] {
			seen[ev] = true
			out = append(out, ev)
		}
	}
	return out
}

// allocEmbedded sets every nil embedded struct pointer of st, as a fired event has them.
func allocEmbedded(st reflect.Value) {
	for i := 0; i < st.NumField(); i++ {
		sf, f := st.Type().Field(i), st.Field(i)
		if !sf.Anonymous || !sf.IsExported() {
			continue
		}
		if f.Kind() == reflect.Pointer && f.IsNil() {
			f.Set(reflect.New(f.Type().Elem()))
		}
		if f = reflect.Indirect(f); f.Kind() == reflect.Struct {
			allocEmbedded(f)
		}
	}
}

// embeddedPaths lists the JS paths of the exported structs embedded in st, at any depth: requestEvent,
// requestEvent.event, ...
func embeddedPaths(st reflect.Type, prefix string) []string {
	var out []string
	for i := 0; i < st.NumField(); i++ {
		f := st.Field(i)
		if !f.Anonymous || !f.IsExported() {
			continue
		}
		p := prefix + jsName(f.Name)
		out = append(out, p)
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			out = append(out, embeddedPaths(ft, p+".")...)
		}
	}
	return out
}

// Every struct embedded in a hook event is reachable by name, as on PocketBase's own engine, and so are the fields it
// promotes, which that engine leaves out for some events.
func TestEventEmbeddedFields(t *testing.T) {
	events := hookEvents(t)
	withRequest := 0
	for _, ev := range events {
		t.Run(ev.Elem().Name(), func(t *testing.T) {
			e := reflect.New(ev.Elem())
			allocEmbedded(e.Elem())

			vm := testVM(t)
			if err := vm.Set("e", e.Interface()); err != nil {
				t.Fatal(err)
			}
			gj := goja.New()
			gj.SetFieldNameMapper(pbjsvm.FieldMapper{})
			if err := gj.Set("e", e.Interface()); err != nil {
				t.Fatal(err)
			}

			paths := embeddedPaths(ev.Elem(), "")
			if len(paths) == 0 {
				t.Fatal("no embedded struct found")
			}
			for _, p := range paths {
				js := "typeof e." + p
				want, err := gj.RunString(js)
				if err != nil {
					t.Fatalf("goja: %s: %v", js, err)
				}
				got, err := vm.RunString(js)
				if err != nil {
					t.Errorf("%s: %v", js, err)
				} else if got.Export() != want.Export() || got.Export() != "object" {
					t.Errorf("%s: %v, goja has %v", js, got.Export(), want)
				}
			}

			if _, ok := ev.Elem().FieldByName("RequestEvent"); !ok {
				return
			}
			withRequest++
			// a promoted field and the embedded struct's own are the same Go field, read and written; only the promoted
			// one is listed, so copying or looping over an event gives what it did before
			if err := vm.Set("rec", core.NewRecord(core.NewBaseCollection("demo"))); err != nil {
				t.Fatal(err)
			}
			got, err := vm.RunString(`(() => {
				e.requestEvent.auth = rec
				const name = e.auth.collection().name
				e.auth = null
				const keys = Object.keys(e)
				return [name, e.requestEvent.auth === null, "request" in e, "response" in e, "requestEvent" in e,
					keys.includes("request"), keys.includes("requestEvent")].join()
			})()`)
			if err != nil {
				t.Fatal(err)
			}
			if want := "demo,true,true,true,true,true,false"; got.Export() != want {
				t.Errorf("got %v, want %s", got.Export(), want)
			}
		})
	}
	if len(events) < 30 || withRequest < 15 {
		t.Fatalf("checked %d event types, %d with a request: the hooks weren't found", len(events), withRequest)
	}
}
