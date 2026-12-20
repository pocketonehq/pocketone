package jsvm

import (
	"errors"
	"testing"
	"time"
)

// RunString that times out returns no value and doesn't read the one the loop writes afterwards: the script is
// still running when Do gives up, and its completion value lands later (a data race the race detector reports, and
// a torn interface value in production).
func TestRunStringTimeoutReturnsNoValue(t *testing.T) {
	vm, err := New(VMConfig{WaitTimeout: 5 * time.Millisecond}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.Close()
	vm.cfg.WaitTimeout = time.Minute
	if err := vm.Set("slow", func() int { time.Sleep(30 * time.Millisecond); return 42 }); err != nil {
		t.Fatal(err)
	}
	vm.cfg.WaitTimeout = 5 * time.Millisecond
	for range 5 {
		res, err := vm.RunString("slow()")
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("RunString = %v, %v; want ErrTimeout", res, err)
		}
		if res.Export() != nil {
			t.Fatalf("a timed-out RunString returned %v", res.Export())
		}
		time.Sleep(40 * time.Millisecond) // let the loop finish it
	}
}
