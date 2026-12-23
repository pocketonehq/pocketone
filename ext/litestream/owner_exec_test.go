//go:build !windows

package litestream

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// app.Restart replaces the process in place (exec). The new image must own the data folder again at once, although the
// lock of the image it replaced can outlive the exec for a moment (seen on macOS, up to 0.1 s, when threads were writing to
// disk): not owning it would skip a staged restore.
func TestOwnerAfterRestartInPlace(t *testing.T) {
	const processes, restarts = 4, 25
	if dir := os.Getenv("LITESTREAM_TEST_OWNER_DIR"); dir != "" { // one of the processes, before or after an exec
		restartInPlace(dir, restarts)
	}
	type result struct {
		out []byte
		err error
	}
	results := make(chan result, processes)
	for range processes {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerAfterRestartInPlace$")
		cmd.Env = append(os.Environ(), "LITESTREAM_TEST_OWNER_DIR="+t.TempDir())
		go func() {
			out, err := cmd.CombinedOutput()
			results <- result{out, err}
		}()
	}
	for range processes {
		if r := <-results; r.err != nil {
			t.Errorf("%v: %s", r.err, r.out)
		}
	}
}

// restartInPlace claims dir and execs itself until it has done so `restarts` times; exit code 1 when a claim fails.
func restartInPlace(dir string, restarts int) {
	n, _ := strconv.Atoi(os.Getenv("LITESTREAM_TEST_OWNER_N"))
	if owner, err := claimOwner(dir); err != nil || !owner {
		fmt.Printf("after %d restarts: owner %v, err %v\n", n, owner, err)
		os.Exit(1)
	}
	if n == restarts {
		os.Exit(0)
	}
	for i := range 4 { // threads in the middle of a write, as a serving app has
		go func() {
			f, err := os.Create(filepath.Join(dir, fmt.Sprint("busy", i)))
			for b := make([]byte, 1<<20); err == nil; err = f.Sync() {
				f.WriteAt(b, 0)
			}
		}()
	}
	time.Sleep(2 * time.Millisecond)
	os.Setenv("LITESTREAM_TEST_OWNER_N", strconv.Itoa(n+1))
	fmt.Println(syscall.Exec(os.Args[0], os.Args, os.Environ()))
	os.Exit(1)
}
