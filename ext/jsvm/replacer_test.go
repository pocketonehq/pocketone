package jsvm

import (
	"reflect"
	"testing"
)

type replaceTarget struct{ n int }

func (r *replaceTarget) Open() string   { return "real" }
func (r *replaceTarget) Hidden() string { return "real" }
func (r *replaceTarget) Shown() string  { return "shown" }

// replaceOuter promotes replaceTarget's methods.
type replaceOuter struct{ *replaceTarget }

type replaceHider struct{}

func (replaceHider) HideField(reflect.Type, reflect.StructField) bool { return false }
func (replaceHider) HideMethod(_ reflect.Type, m reflect.Method) bool { return m.Name != "Shown" }
func (replaceHider) ReplaceMethod(_ reflect.Type, m reflect.Method) func(any) any {
	if m.Name == "Hidden" {
		return nil
	}
	return func(recv any) any {
		return func(add int) int {
			if o, ok := recv.(*replaceOuter); ok {
				return o.n + add
			}
			return recv.(*replaceTarget).n + add
		}
	}
}

// JS gets the function a js.Replacer gives for a hidden method, for the value it read the method from. A hidden method
// without one stays hidden, and one that isn't hidden stays itself.
func TestReplacedHiddenMethod(t *testing.T) {
	vm := testVM(t)
	vm.Hider = replaceHider{}
	vm.Set("a", &replaceTarget{n: 1})
	vm.Set("b", &replaceTarget{n: 2})
	vm.Set("outer", &replaceOuter{&replaceTarget{n: 3}})
	v, err := vm.RunString(`[a.open(10), b.open(10), outer.open(10), typeof a.hidden, "open" in a, "hidden" in a, a.shown()].join()`)
	if err != nil || v.Export() != "11,12,13,undefined,true,false,shown" {
		t.Errorf("%v %v", v, err)
	}
}
