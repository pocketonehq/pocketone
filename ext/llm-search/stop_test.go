package llmsearch

import (
	"context"
	"testing"
	"time"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	embedv1 "pocketone.dev/ext/contracts/llm/embed/v1"
	searchv1 "pocketone.dev/ext/contracts/llm/search/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
)

// gatedEmbed blocks every Embed call until release is closed; with honorCtx it also returns when ctx ends.
type gatedEmbed struct {
	*fakeEmbed
	entered  chan struct{}
	release  chan struct{}
	honorCtx bool
}

func (g *gatedEmbed) Embed(ctx context.Context, a extkit.Auth, in embedv1.EmbedInput) (embedv1.Result, error) {
	select {
	case g.entered <- struct{}{}:
	default:
	}
	if g.honorCtx {
		select {
		case <-g.release:
		case <-ctx.Done():
			return embedv1.Result{}, ctx.Err()
		}
	} else {
		<-g.release
	}
	return g.fakeEmbed.Embed(ctx, a, in)
}

func (g *gatedEmbed) Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return g.fakeEmbed.Models(ctx, a, in)
}

type gatedExt struct{ e *gatedEmbed }

func (gatedExt) Name() string { return "gated-embed" }
func (gatedExt) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("llm.embed/v1")}
}
func (x gatedExt) Register(app core.App, _ extkit.Config) error {
	embedv1.Contract.Provide(app, x.e)
	return nil
}

// stopApp is what a runtime (Pocker) does to stop an app: terminate hooks, then its databases close.
func stopApp(app core.App) error {
	return app.OnTerminate().Trigger(&core.TerminateEvent{App: app}, func(e *core.TerminateEvent) error {
		return e.App.ResetBootstrapState()
	})
}

// startDraining starts an app whose background worker is inside an embedding call when it returns.
func startDraining(t *testing.T, honorCtx bool) (core.App, *gatedEmbed) {
	t.Helper()
	background = true
	t.Cleanup(func() { background = false })
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	g := &gatedEmbed{fakeEmbed: &fakeEmbed{}, entered: make(chan struct{}, 1), release: make(chan struct{}), honorCtx: honorCtx}
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), gatedExt{g}, New()}, nil, nil); err != nil {
		t.Fatal(err)
	}
	ss := searchv1.Contract.Must(app)
	if _, err := ss.Ensure(ctx, extkit.Internal, searchv1.EnsureInput{Name: "kb"}); err != nil {
		t.Fatal(err)
	}
	add(t, ss, "kb", "guide.md", guide)
	select {
	case <-g.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker never called the model")
	}
	return app, g
}

func waitWorkerExit(t *testing.T, s *service) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		running := s.workerRunning
		s.mu.Unlock()
		if !running {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the worker never exited")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Stopping an app mid-drain (del-1, Dec 19): the stop waits for the worker, which ends with its context, before the
// databases close.
func TestStopWaitsForWorker(t *testing.T) {
	app, _ := startDraining(t, true)
	s := of(app)
	before := extkit.RecoveredPanics()
	if err := stopApp(app); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	running := s.workerRunning
	s.mu.Unlock()
	if running {
		t.Fatal("the databases closed while the worker was still running")
	}
	if n := extkit.RecoveredPanics(); n != before {
		t.Fatalf("%d panics during the stop", n-before)
	}
}

// A model call that ignores its context outlives the stop's wait; when it returns, the worker sees its context ended
// and stops without touching the closed databases.
func TestStopWorkerOutlivesWait(t *testing.T) {
	old := extkit.StopWait
	extkit.StopWait = 20 * time.Millisecond
	t.Cleanup(func() { extkit.StopWait = old })
	app, g := startDraining(t, false)
	s := of(app)
	before := extkit.RecoveredPanics()
	if err := stopApp(app); err != nil {
		t.Fatal(err)
	}
	if app.IsBootstrapped() {
		t.Fatal("the app should have stopped")
	}
	close(g.release)
	waitWorkerExit(t, s)
	if n := extkit.RecoveredPanics(); n != before {
		t.Fatalf("the worker touched the closed databases (%d panics recovered)", n-before)
	}
}

// Work queued after the stop (a hook or a late request kicking the worker) never reaches the closed databases.
func TestKickAfterStop(t *testing.T) {
	app, g := startDraining(t, true)
	s := of(app)
	if err := stopApp(app); err != nil {
		t.Fatal(err)
	}
	close(g.release)
	before := extkit.RecoveredPanics()
	for range 50 {
		s.kickWorker()
		waitWorkerExit(t, s)
	}
	if n := extkit.RecoveredPanics(); n != before {
		t.Fatalf("a kick after the stop touched the closed databases (%d panics recovered)", n-before)
	}
}
