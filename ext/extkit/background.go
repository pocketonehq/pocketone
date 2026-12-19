package extkit

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

// StopWait is how long an app's shutdown waits for its background goroutines ([Go]) to return after their context
// ends, before it closes the app's databases anyway. A goroutine still running then may find the databases gone; its
// panic is recovered and logged.
var StopWait = 10 * time.Second

// Go runs fn on its own goroutine as background work of app: fn's ctx ends when the app's bootstrap is cleared (it
// stops or restarts), and the clearing waits (up to [StopWait]) for fn to return before the app's databases close. A
// panic in fn is recovered and logged with the app's id ([AppID]) and name, so it never takes down the process: on a
// multisite host every instance shares it. fn should return soon after ctx ends and check ctx.Err() before touching
// the app's databases.
//
// Work started after the app's bootstrap was cleared, until it bootstraps again, runs with a context that has already
// ended.
func Go(app core.App, name string, fn func(ctx context.Context)) {
	g := groupOf(app)
	ctx, done := g.add(name)
	go func() {
		defer done()
		defer Recover(app, name)
		fn(ctx)
	}()
}

// GoDetached runs fn on its own goroutine with only the panic guard of [Go]: nothing waits for it and nothing ends it.
// It's for work that stops or restarts the app itself (a restore, app.Restart), which the app's shutdown can't wait
// for.
func GoDetached(app core.App, name string, fn func()) {
	go func() {
		defer Recover(app, name)
		fn()
	}()
}

// Recover, deferred directly (defer extkit.Recover(app, "name")), recovers a panic on the current goroutine and logs it
// with its stack, the app's id and name. app may be nil (process-wide work): it logs to slog's default logger, as it
// does for an app that has stopped (its logger writes to its closed databases).
func Recover(app core.App, name string) {
	r := recover()
	if r == nil {
		return
	}
	recovered.Add(1)
	id := ""
	if app != nil {
		id = AppID(app)
	}
	args := []any{"instance", id, "work", name, "panic", fmt.Sprint(r), "stack", string(debug.Stack())}
	if app != nil && app.IsBootstrapped() {
		func() {
			defer func() {
				if recover() != nil {
					slog.Default().Error("background panic recovered", args...)
				}
			}()
			app.Logger().Error("background panic recovered", args...)
		}()
		return
	}
	slog.Default().Error("background panic recovered", args...)
}

var recovered atomic.Int64

// RecoveredPanics is how many panics [Recover] has recovered in this process.
func RecoveredPanics() int64 { return recovered.Load() }

const backgroundKey = "pocketone.extkit.background"

// group is an app's background work.
type group struct {
	app     core.App
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	running map[int]string // work id -> name
	next    int
	idle    *sync.Cond // signalled when running empties
}

func groupOf(app core.App) *group {
	return app.Store().GetOrSet(backgroundKey, func() any {
		g := &group{app: app, running: map[int]string{}}
		g.idle = sync.NewCond(&g.mu)
		g.ctx, g.cancel = context.WithCancel(context.Background())
		app.OnBootstrapClear().Bind(&hook.Handler[*core.BootstrapEvent]{
			// first, before anything else releases what the work may use
			Priority: -1 << 30,
			Func: func(e *core.BootstrapEvent) error {
				g.stop(StopWait)
				return e.Next()
			},
		})
		// an app that bootstraps again (a restart) starts its new work with a live context
		app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
			if err := e.Next(); err != nil {
				return err
			}
			g.mu.Lock()
			if g.ctx.Err() != nil {
				g.ctx, g.cancel = context.WithCancel(context.Background())
			}
			g.mu.Unlock()
			return nil
		})
		return g
	}).(*group)
}

func (g *group) add(name string) (context.Context, func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	id := g.next
	g.next++
	g.running[id] = name
	return g.ctx, func() {
		g.mu.Lock()
		delete(g.running, id)
		if len(g.running) == 0 {
			g.idle.Broadcast()
		}
		g.mu.Unlock()
	}
}

// stop ends the running work's context and waits up to wait for it to return. Work started from now until the app
// bootstraps again gets the ended context.
func (g *group) stop(wait time.Duration) {
	g.mu.Lock()
	cancel := g.cancel
	g.mu.Unlock()
	cancel()

	finished := make(chan struct{})
	go func() {
		g.mu.Lock()
		for len(g.running) > 0 {
			g.idle.Wait()
		}
		g.mu.Unlock()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(wait):
		g.mu.Lock()
		var names []string
		for _, n := range g.running {
			names = append(names, n)
		}
		g.mu.Unlock()
		sort.Strings(names)
		g.app.Logger().Warn("background work still running at shutdown", "instance", AppID(g.app), "work", names,
			"waited", wait.String())
	}
}
