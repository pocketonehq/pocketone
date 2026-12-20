package docker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"testing"
	"time"

	"pocketone.dev/ext/multisite"
)

// fakeDocker answers the Engine API on a unix socket: /version, and h for everything else.
func fakeDocker(t *testing.T, h http.HandlerFunc) *engine {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "dk")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "d.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/version" {
			_, _ = io.WriteString(w, `{"ApiVersion":"1.47"}`)
			return
		}
		h(w, r)
	})}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })
	return newEngine(sock)
}

func quietRuntime(e *engine) *Runtime {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return &Runtime{e: e, log: log, ctrs: map[string]*ctr{}, bg: context.Background(),
		watch: multisite.NewScriptWatcher(log, func(string) {}), cfg: Config{DataRoot: "/data", StopGrace: time.Second}}
}

// A container the daemon couldn't stop or remove stays recorded as running, and maintenance doesn't run on its
// files while it may still have them open.
func TestFailedStopKeepsContainer(t *testing.T) {
	rt := quietRuntime(fakeDocker(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"daemon busy"}`, http.StatusInternalServerError)
	}))
	c := &ctr{inst: "a", container: "c1", port: 5000}
	c.running.Store(true)
	c.portNow.Store(5000)
	rt.ctrs["a"] = c

	rt.Stop(context.Background(), "a")
	if c.container != "c1" || !c.running.Load() || c.portNow.Load() != 5000 {
		t.Fatalf("a failed stop forgot the container: %q running %v", c.container, c.running.Load())
	}
	ran := false
	err := rt.WithInstanceStopped(context.Background(), "a", func(string) error { ran = true; return nil })
	if err == nil || ran {
		t.Fatalf("maintenance ran with the container still up (err %v)", err)
	}
}

// A request that was proxied to an old container doesn't wipe the new one, even when the new one got the same port.
func TestForgetOnlyItsContainer(t *testing.T) {
	rt := quietRuntime(nil)
	c := &ctr{inst: "a", container: "new", port: 5000}
	c.running.Store(true)
	c.portNow.Store(5000)
	rt.forget(proxied{c: c, port: 5000, container: "old"})
	if c.container != "new" || !c.running.Load() {
		t.Fatal("a stale request forgot the new container on the same port")
	}
	rt.forget(proxied{c: c, port: 5000, container: "new"})
	if c.container != "" || c.running.Load() {
		t.Fatal("the container that stopped answering wasn't forgotten")
	}
}

// The output pipe is done (and a failed start can report) without waiting for the instance's lock, which the
// start holds.
func TestPipeDoneWhileLocked(t *testing.T) {
	rt := quietRuntime(nil)
	c := rt.get("a")
	c.mu.Lock()
	defer c.mu.Unlock()
	piped := rt.pipeOutput("a", "c1", io.NopCloser(strings.NewReader("")))
	select {
	case <-piped:
	case <-time.After(time.Second):
		t.Fatal("the output pipe waited for the instance's lock")
	}
}

// Maintenance works on the folder the container mounts: Instance.Dir when set.
func TestInstanceDirHonoursDir(t *testing.T) {
	rt := quietRuntime(nil)
	d := multisite.NewDirectory(slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.Put(multisite.Instance{ID: "a", Dir: "/elsewhere/a"})
	rt.dir = d
	if got := rt.InstanceDir("a"); got != "/elsewhere/a" {
		t.Fatalf("InstanceDir = %q, the container mounts /elsewhere/a", got)
	}
	if got := rt.InstanceDir("b"); got != "/data/b" {
		t.Fatalf("InstanceDir(b) = %q", got)
	}
}

// While an instance is under maintenance, nothing starts its container: a request that got past Precheck before the
// hold (and goes again after the container was stopped) is refused, not given a fresh container on the files being
// changed.
func TestNoStartDuringMaintenance(t *testing.T) {
	calls := 0
	rt := quietRuntime(fakeDocker(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, `{"message":"no"}`, http.StatusInternalServerError)
	}))
	inst := multisite.Instance{ID: "a", Version: "0.36.9"}
	inside := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- rt.WithInstanceStopped(context.Background(), "a", func(string) error {
			close(inside)
			_, err := func() (port int, err error) {
				defer func() {
					if p := recover(); p != nil {
						err = fmt.Errorf("tried to start it: %v", p)
					}
				}()
				return rt.ensure(context.Background(), rt.get("a"), inst)
			}()
			return err
		})
	}()
	<-inside
	err := <-done
	if !errors.Is(err, errHeld) || calls != 0 {
		t.Fatalf("ensure during maintenance: %v (%d daemon calls), want errHeld and no calls", err, calls)
	}
	// after maintenance it starts again as usual (here the version lookup fails, which is past the hold)
	if _, err := rt.ensure(context.Background(), rt.get("a"), inst); errors.Is(err, errHeld) {
		t.Fatal("still held after maintenance")
	}
}
