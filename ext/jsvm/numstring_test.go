package jsvm

import (
	"strings"
	"testing"
)

// TestNumberToGoString: a JS number passed where Go takes a string reads as JS's String() writes it, as on goja.
func TestNumberToGoString(t *testing.T) {
	vm := newVM(t, VMConfig{})
	var got []string
	if err := vm.Set("take", func(s string) { got = append(got, s) }); err != nil {
		t.Fatal(err)
	}
	evalOK(t, vm, `take(88212083); take(1234567890); take(1.5); take(-0.25); take(1e21); take(NaN); take(Infinity); take(2 ** 53)`)
	want := "88212083,1234567890,1.5,-0.25,1e+21,NaN,Infinity,9007199254740992"
	if strings.Join(got, ",") != want {
		t.Fatalf("got %v, want %s", got, want)
	}
}
