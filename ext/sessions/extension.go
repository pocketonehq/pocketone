// Package sessions limits interactive logins and lets accounts sign out individual sessions.
package sessions

import (
	"fmt"
	"slices"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	scopesv1 "pocketone.dev/ext/contracts/scopes/v1"
	sessionsv1 "pocketone.dev/ext/contracts/sessions/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's configuration key.
const Name = "sessions"

// Config supplies the defaults for each app.
type Config struct {
	Collections []string `json:"collections"`
	Limits      Limits   `json:"limits"`
}

// Extension can be shared by every app on a host.
type Extension struct{ cfg Config }

// New manages only the auth collections explicitly selected by the operator.
func New(cfg Config) *Extension {
	cfg.Collections = slices.Clone(cfg.Collections)
	return &Extension{cfg}
}

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("sessions/v1", "superdash.pages/v1"),
		Requires:   extkit.IDs("kv/v1"),
		WorksWith:  extkit.IDs("scopes/v1", "settings/v1", "api-tokens/v1"),
	}
}

type service struct {
	app      core.App
	defaults Limits
	bind     sync.Mutex // Claiming an unbound realtime client is a read followed by a write.
}

// Register installs one provider per app. Resolve collections once migrations have run.
func (x *Extension) Register(app core.App, layers extkit.Config) error {
	cfg, err := x.cfg.forApp(layers)
	if err != nil {
		return err
	}
	s := &service{app: app, defaults: cfg.Limits}
	sessionsv1.Contract.Provide(app, s)
	settingsv1.Add(app, s)
	provideSuperdash(app)
	extkit.Cron(app, Name, "cleanup", "0 * * * *", s.cleanup)
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		ids := make([]string, 0, len(cfg.Collections))
		for _, ref := range cfg.Collections {
			c, err := app.FindCachedCollectionByNameOrId(ref)
			if err != nil || !c.IsAuth() || c.Name == core.CollectionNameSuperusers || slices.Contains(ids, c.Id) {
				return fmt.Errorf("sessions: expected a distinct auth collection, got %q", ref)
			}
			ids = append(ids, c.Id)
		}
		if len(ids) > 0 {
			s.bindHooks(ids)
			s.bindRouter(e.Router, ids)
		}
		return e.Next()
	})
	return nil
}

func (s *service) bindHooks(ids []string) {
	app := s.app
	for _, id := range ids {
		scopesv1.AddDefault(app, Name, scopesv1.Default{Name: id, Grant: []string{"sessions:read", "sessions:revoke"},
			Description: "List and end your own interactive sessions.",
			WhoOf: func() string {
				c, err := app.FindCachedCollectionByNameOrId(id)
				if err != nil {
					return ""
				}
				return c.Name
			}})
	}
	// A new router can serve the same app. Replace the previous handlers by ID.
	app.OnRecordAuthRefreshRequest(ids...).Bind(&hook.Handler[*core.RecordAuthRefreshRequestEvent]{Id: Name, Func: func(e *core.RecordAuthRefreshRequestEvent) error {
		e.Set("sessions.refresh", true)
		return e.Next()
	}})
	app.OnRecordAuthRequest(ids...).Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Id: Name, Priority: -100, Func: s.issue})
	app.OnRecordUpdateExecute(ids...).Bind(&hook.Handler[*core.RecordEvent]{Id: Name, Func: s.accountChange})
	app.OnRecordDeleteExecute(ids...).Bind(&hook.Handler[*core.RecordEvent]{Id: Name, Func: s.accountChange})
	app.OnCollectionDeleteExecute(ids...).Bind(&hook.Handler[*core.CollectionEvent]{Id: Name, Func: s.deleteCollection})
	app.OnRealtimeSubscribeRequest().Bind(&hook.Handler[*core.RealtimeSubscribeRequestEvent]{Id: Name, Func: s.subscribe})
	app.OnRealtimeMessageSend().Bind(&hook.Handler[*core.RealtimeMessageEvent]{Id: Name, Func: s.send})
}

func (s *service) bindRouter(router *router.Router[*core.RequestEvent], ids []string) {
	// API Tokens establishes the credential kind immediately after native auth.
	router.Bind(&hook.Handler[*core.RequestEvent]{Id: "sessionsAuth", Priority: apis.DefaultLoadAuthTokenMiddlewarePriority + 2, Func: func(e *core.RequestEvent) error {
		if e.Auth != nil && slices.Contains(ids, e.Auth.Collection().Id) {
			return s.authenticate(e)
		}
		return e.Next()
	}})
}
