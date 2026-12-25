package jsvm

import (
	"runtime"
	"testing"
)

type sameItem struct{ Name string }

type sameBox struct {
	Items []*sameItem
	Item  *sameItem
	Map   map[string]any
	Inner sameItem // at the box's own address when it's the first field
}

type sameFirst struct{ Inner sameItem }

// A wrapper stands for what Go held when JS read it, not for the place it was read from.
func TestSameObjectAfterGoReorders(t *testing.T) {
	vm := newVM(t, VMConfig{})
	a, b := &sameItem{"a"}, &sameItem{"b"}
	box := &sameBox{Items: []*sameItem{a, b}, Item: a, Map: map[string]any{"x": a}}
	vm.Set("box", box)
	vm.Set("swap", func() {
		box.Items[0], box.Items[1] = box.Items[1], box.Items[0]
		box.Item = b
		box.Map = map[string]any{"x": b}
	})
	vm.Set("nameOf", func(i *sameItem) string { return i.Name })
	vm.Set("first", &sameFirst{sameItem{"inner"}})
	run(t, vm, `
		const first0 = box.items[0], item = box.item, map = box.map
		if (first0 !== item || map.x !== item) throw new Error("one Go object, two JS objects")
		swap()
		if (first0.name !== "a" || item.name !== "a" || nameOf(first0) !== "a" || map.x !== first0) throw new Error("the wrapper changed: " + first0.name)
		if (box.items[1] !== first0 || box.items[0] !== box.item || box.item === item || box.map === map) throw new Error("after the swap")
		if (first === first.inner || first.inner !== first.inner || first.inner.name !== "inner") throw new Error("a struct and its first field are two objects")
		first.inner.name = "set"
		if (first.inner.name !== "set") throw new Error("writes stick")
	`)
}

// The table of JS objects keeps nothing alive: an object JS drops, in a cycle or not, leaves it.
func TestSameObjectIsFreed(t *testing.T) {
	vm := newVM(t, VMConfig{})
	vm.Set("make", func() *sameItem { return &sameItem{"x"} })
	var before, after, bytesBefore, bytesAfter int64
	count := func(n, bytes *int64) {
		if err := vm.Do(func() { C.JS_RunGC(vm.a); *n, *bytes = int64(len(vm.objects)), vm.goBytes }); err != nil {
			t.Fatal(err)
		}
	}
	run(t, vm, `make()`)
	count(&before, &bytesBefore)
	for range 20 {
		run(t, vm, `(() => {
			for (let i = 0; i < 1000; i++) { const o = { item: make() }; if (i % 2) o.self = o }
		})()`)
		runtime.GC() // Go may reuse the addresses
	}
	count(&after, &bytesAfter)
	if after != before || bytesAfter != bytesBefore {
		t.Fatalf("%d objects (%d bytes) before, %d (%d) after", before, bytesBefore, after, bytesAfter)
	}
}

// A shared object is charged for what it grew to, once.
func TestSameObjectCharge(t *testing.T) {
	vm := newVM(t, VMConfig{MemoryLimit: 32 << 20})
	list := &struct{ Data []byte }{}
	vm.Set("get", func() any { return list })
	vm.Set("grow", func() { list.Data = make([]byte, 8<<20) })
	charged := func() (n int64) {
		if err := vm.Do(func() { n = vm.goBytes }); err != nil {
			t.Fatal(err)
		}
		return n
	}
	run(t, vm, `globalThis.held = get()`)
	small := charged()
	run(t, vm, `grow(); for (let i = 0; i < 50; i++) if (get() !== held) throw new Error("not the same")`)
	if grew := charged() - small; grew < 8<<20 || grew > 9<<20 {
		t.Fatalf("charged %d more for 8 MB", grew)
	}
	run(t, vm, `held = null`)
	if left := charged(); left > small {
		t.Fatalf("%d still charged, %d before", left, small)
	}
}
