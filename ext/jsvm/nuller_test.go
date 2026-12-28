package jsvm

import (
	"reflect"
	"testing"
)

type nullTarget struct {
	Off    func() string
	Hidden func() string
	Shown  string
}

type nullHider struct{}

func (nullHider) HideField(_ reflect.Type, f reflect.StructField) bool     { return f.Name != "Shown" }
func (nullHider) HideMethod(reflect.Type, reflect.Method) bool             { return false }
func (nullHider) NullableField(_ reflect.Type, f reflect.StructField) bool { return f.Name == "Off" }

// JS sets a field a js.Nuller names to null or undefined, and nothing else; it still can't read it. Other hidden
// fields refuse null too.
func TestNullableHiddenField(t *testing.T) {
	vm := testVM(t)
	vm.Hider = nullHider{}
	fn := func() string { return "go" }
	for _, value := range []string{"null", "undefined"} {
		o := &nullTarget{Off: fn, Hidden: fn}
		vm.Set("o", o)
		if _, err := vm.RunString(`o.off = ` + value); err != nil || o.Off != nil {
			t.Errorf("off = %s: %v, set %v", value, err, o.Off != nil)
		}
	}
	o := &nullTarget{Off: fn, Hidden: fn, Shown: "s"}
	vm.Set("o", o)
	for _, code := range []string{`o.off = () => "js"`, `o.off = {}`, `o.off = 0`, `o.off = false`, `o.hidden = null`} {
		if _, err := vm.RunString(code); err == nil {
			t.Errorf("%s: want it refused", code)
		}
	}
	if o.Off == nil || o.Hidden == nil {
		t.Error("a refused assignment changed the field")
	}
	v, err := vm.RunString(`typeof o.off + typeof o.hidden + Object.keys(o).join()`)
	if err != nil || v.Export() != "undefinedundefinedshown" {
		t.Errorf("reading: %v %v", v, err)
	}
}
