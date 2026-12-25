package jsvm

import (
	"reflect"
	"time"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

// Config is the engine's configuration. The hook and migration fields mean what they mean in PocketBase's
// plugins/jsvm.
type Config struct {
	// OnInit runs after the app's VM is set up (after the extensions' OnInit), to add globals.
	OnInit func(rt js.Runtime)

	// HooksWatch restarts the app when a file in HooksDir changes.
	HooksWatch bool
	// HooksDir is the hooks folder (default pb_data/../pb_hooks).
	HooksDir string
	// HooksFilesPattern picks the hook files (default `^.*(\.pb\.js|\.pb\.ts)$`).
	HooksFilesPattern string
	// HooksPoolSize is accepted for compatibility with plugins/jsvm and ignored: each app has one VM.
	HooksPoolSize int

	// MigrationsDir is the migrations folder (default pb_data/../pb_migrations).
	MigrationsDir string
	// MigrationsFilesPattern picks the migration files (default `^.*(\.js|\.ts)$`).
	MigrationsFilesPattern string
	// MigrationMemoryLimit is the VM's memory limit while a migration file loads and runs (default 512 MB, never
	// below VM.MemoryLimit). A migration that imports data inline can need several times its size to parse.
	MigrationMemoryLimit int64

	// TypesDir is where types.d.ts (rewritten at every start) and tsconfig.json (written once, never overwritten)
	// go: default the project root, the folder holding HooksDir. With hooks from a js.HookFiler (embedded) and no
	// TypesDir, neither is written.
	TypesDir string

	// QuickJS is the engine's settings for this app: the `quickjs` section of pocketone.yaml on a single app, an
	// instance's `extensions.quickjs` on a multisite host.
	QuickJS Settings

	// VM sets the engine's limits (memory, CPU and wall time per task, queue, async calls).
	VM VMConfig

	// Extensions are values with any of the extkit/js extension methods (js.Initer, js.Caller, js.HTTPClienter,
	// js.HookFiler, js.MigrationFiler, js.Moduler, js.Loader, js.Binder).
	Extensions []any
}

// Settings are how the engine runs an app's code.
type Settings struct {
	Strict *bool `yaml:"strict" json:"strict,omitempty" doc:"Run hook files (*.pb.js, *.pb.cjs, *.pb.cts) in strict mode. On unless false. With false, assigning a variable that was never declared makes a global that every request shares; a file or function that starts with \"use strict\" is still strict. ES modules are always strict."`
}

func (s Settings) strict() bool { return s.Strict == nil || *s.Strict }

// Section is the `quickjs` section of a single app's pocketone.yaml. A multisite host reads the same settings from
// pocker's isolate_config and each instance's `extensions.quickjs`.
var Section = extkit.NewSection("quickjs", Settings{}, "How a single app's hooks run on the QuickJS engine. On a multisite host it doesn't reach the instances: use pocker's isolate_config, or an instance's `extensions.quickjs`.")

// NoLimit turns a VMConfig limit off: PocketBase's own engine has no memory or time limits, and an app that is alone in
// its process needs none (standard.Set.Register sets this for every limit left at 0). A StackSize of NoLimit is
// maxStackSlots, as deep as a Go stack safely goes.
const NoLimit = -1

// VMConfig is one VM's limits. 0 is each one's default, meant for a host that runs several owners' apps in one process.
// MemoryLimit, StackSize, TaskBudget, WaitTimeout, AwaitLimit, TaskWall and MaxSleep also take NoLimit.
type VMConfig struct {
	// MemoryLimit caps JS heap + estimated Go memory held through handles, in bytes.
	MemoryLimit int64
	// StackSize caps how deep JS calls may nest, in QuickJS stack slots (about one per JS call frame; 0 = 5000).
	// Deeper recursion throws "InternalError: stack overflow". A hook run by a Go call that JS waits for (a save, a
	// transaction) counts from where that JS stands.
	StackSize int
	// TaskBudget is the JS time one task (a hook, a request, a promise continuation) may use. Time spent in Go
	// calls and waiting for async results doesn't count.
	TaskBudget time.Duration
	// QueueSize caps the tasks waiting for the loop; more fail fast with ErrBusy.
	QueueSize int
	// WaitTimeout bounds how long a Go caller waits for a JS call's synchronous part (its time in the queue
	// included, its time in a hook event's next() not). Awaits after it are bounded by AwaitLimit instead.
	WaitTimeout time.Duration
	// AwaitLimit bounds how long a Go caller waits for an async handler (a request, a hook, a cron job) to settle
	// once its synchronous part has run (default 15 min). Time the handler spends awaiting async Go calls
	// (`.async`, sleep.async, provider calls) counts here, not toward TaskBudget or TaskWall, which bound each
	// stretch of JS between awaits. When the limit passes, or the request the handler serves is abandoned (the client
	// went away), the handler stops: async Go calls it started are cancelled, the code after its await never runs
	// (unless another call waits for it too), and a hook event's next() throws.
	AwaitLimit time.Duration
	// TaskWall caps one JS call's wall time, Go calls included (a loop over Go calls never hits TaskBudget), except the
	// time it spends in a hook event's next().
	TaskWall time.Duration
	// MaxSleep caps sleep() (default 10 s).
	MaxSleep time.Duration
	// MaxTimers caps the timers (setTimeout, setInterval) pending per VM (default 1024).
	MaxTimers int
	// MaxAsync caps the async Go calls in flight per VM (default 256). e.next.async() doesn't count.
	MaxAsync int
	shared   *budget // a worker's: the memory limit it has with its app
	// Shared types are alive anyway (the app, DB pools): handles to them aren't charged for what they reach.
	Shared func(t reflect.Type) bool
	// Blocking says whether a Go method on a receiver of this type may wait (I/O, a lock, JS): other JS runs during
	// those calls. A hook event's next() always counts as one.
	Blocking func(recv reflect.Type) bool
}

// OrNoLimits is c with the time, memory and depth limits left at 0 turned off.
func (c VMConfig) OrNoLimits() VMConfig {
	for _, d := range []*time.Duration{&c.TaskBudget, &c.WaitTimeout, &c.AwaitLimit, &c.TaskWall, &c.MaxSleep} {
		if *d == 0 {
			*d = NoLimit
		}
	}
	if c.MemoryLimit == 0 {
		c.MemoryLimit = NoLimit
	}
	if c.StackSize == 0 {
		c.StackSize = NoLimit
	}
	return c
}

// What NoLimit becomes: values the engine can add to and compare without overflowing.
const (
	unlimitedTime   = 1 << 61 // ns, 73 years
	unlimitedMemory = 1 << 62
)

func (c *VMConfig) defaults() {
	for _, d := range []*time.Duration{&c.TaskBudget, &c.WaitTimeout, &c.AwaitLimit, &c.TaskWall, &c.MaxSleep} {
		if *d < 0 {
			*d = unlimitedTime
		}
	}
	if c.MemoryLimit < 0 {
		c.MemoryLimit = unlimitedMemory
	}
	if c.StackSize < 0 {
		c.StackSize = maxStackSlots
	}
	if c.MemoryLimit == 0 {
		c.MemoryLimit = 64 << 20
	}
	if c.TaskBudget == 0 {
		c.TaskBudget = 5 * time.Second
	}
	if c.QueueSize == 0 {
		c.QueueSize = 1024
	}
	if c.WaitTimeout == 0 {
		c.WaitTimeout = 30 * time.Second
	}
	if c.AwaitLimit == 0 {
		c.AwaitLimit = 15 * time.Minute
	}
	if c.TaskWall == 0 {
		c.TaskWall = 30 * time.Second
	}
	if c.MaxSleep == 0 {
		c.MaxSleep = 10 * time.Second
	}
	if c.MaxTimers == 0 {
		c.MaxTimers = 1024
	}
	if c.StackSize == 0 {
		c.StackSize = defaultStackSlots
	}
	if c.MaxAsync == 0 {
		c.MaxAsync = 256
	}
}
