// Package oauthserver is the OAuth server (oauth/v1): it makes the app an OAuth 2.1 authorization server whose access
// tokens are the app's API tokens (api-tokens/v1, issued through api-tokens.issue/v1). `pocketone login` signs in
// through it in the browser (loopback redirect + PKCE) or with a device code, and MCP clients can register themselves
// and connect.
//
// Endpoints: /.well-known/oauth-authorization-server (RFC 8414), and under /api/_c/oauth/v1/: authorize (sign-in +
// consent pages), token (authorization code + PKCE S256, refresh, device code), device (RFC 8628), revoke (RFC 7009),
// register (RFC 7591, off by default).
package oauthserver

import (
	"context"
	"pocketone.dev/ext/contracts/types/grant/v1"

	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	issuev1 "pocketone.dev/ext/contracts/api-tokens/issue/v1"
	apitokensv1 "pocketone.dev/ext/contracts/api-tokens/v1"
	templatesv1 "pocketone.dev/ext/contracts/templates/v1"
	"pocketone.dev/ext/extkit"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	oauthv1 "pocketone.dev/ext/contracts/oauth/v1"
)

const (
	oauthStoreKey = "oauthServer"
	// keyName is where the server's HMAC key lives in the app's key-value store (kv/v1), private to Go. The name is
	// from when the server was part of ext/api-tokens; it stays so existing apps keep their key.
	keyName = "_api-tokens/oauth-server"
	// legacyParam is the _params row the key had before kv/v1; the first load moves it to keyName.
	// Remove once every app has started on a release with kv/v1.
	legacyParam = "oauth_server"

	// refreshPrefix starts a refresh token's secret (access tokens are API tokens: pbt_...).
	refreshPrefix = "pbr_"

	// CLIClientId is the built-in public client `pocketone login` uses: loopback redirects and device codes.
	CLIClientId = "pocketone-cli"

	// MetadataPath is the server's metadata (oauth/v1's; clients find oauth/v1 in remote/v1's whoami).
	MetadataPath = oauthv1.MetadataPath
)

// Branding styles the built-in pages.
type Branding struct {
	// Name shown on the pages (default: Settings → Application name).
	Name string
	// LogoURL, if set, is shown above the form.
	LogoURL string
	// Accent is the button color (CSS color, default #16161a).
	Accent string
	// Footer is plain text under the form.
	Footer string
}

// Config is set by whoever builds the binary.
type Config struct {
	// Collections are the auth collections (names) whose records may sign in and authorize clients. Default (empty):
	// _superusers and every auth collection, resolved on each request. The sign-in page signs in app users (the
	// collections other than _superusers) by default and _superusers behind a "Sign in as a superuser" link. Their
	// records must also be allowed to own API tokens: when api-tokens' Collections is narrowed, list them
	// there too (its default is every auth collection). A collection that can't hold tokens shows an error on the
	// page and logs a warning.
	Collections []string

	// AccessTTL is an access token's lifetime (default 30 days); RefreshTTL a refresh token's (default 180 days,
	// renewed on each use).
	AccessTTL  time.Duration
	RefreshTTL time.Duration

	// DynamicRegistration turns on POST /oauth/register (RFC 7591), e.g. for MCP connectors. An extension can also turn
	// it on later with [Server.EnableDynamicRegistration].
	DynamicRegistration bool

	// CIMDHosts are the hosts whose https client ids are trusted as client ID metadata documents (the client id is
	// the URL of a JSON document with its name and redirect URIs). Default: claude.ai, claude.com. Set to an empty,
	// non-nil slice to turn CIMD off.
	CIMDHosts []string

	// HTTPClient fetches client metadata documents (default: 5 s timeout).
	HTTPClient *http.Client

	// Issuer is the server's public base URL (default: the request's scheme and host; https when the request is TLS or
	// X-Forwarded-Proto says so).
	Issuer string

	Branding Branding

	// Render, if set, renders a page instead of the "oauth" template set (return handled=false to fall back to it).
	Render func(e *core.RequestEvent, page string, data PageData) (handled bool, err error)

	// Now is the clock (tests).
	Now func() time.Time
}

// Server is the OAuth server of one app. Get it with [For].
type Server struct {
	app core.App
	cfg Config

	router  *router.Router[*core.RequestEvent] // for in-process calls to the auth API
	muxOnce sync.Once
	mux     http.Handler
	muxErr  error
	warned  sync.Map // collection name -> true: "can't hold tokens" logged

	mu     sync.Mutex
	secret []byte

	limiter *limiter

	dcr  atomic.Bool
	cimd sync.Map // client id URL -> cimdEntry

	ttls sync.Map // resource path -> time.Duration (0: never expires), see SetAccessTTL
}

// SetAccessTTL sets the lifetime of access tokens issued for a resource on this server (by its URL path, e.g.
// "/mcp"); 0 means they never expire (revoke them instead). Other tokens use Config.AccessTTL. ext/mcp uses it so an
// agent's connection isn't signed out.
func (s *Server) SetAccessTTL(resourcePath string, ttl time.Duration) {
	s.ttls.Store(strings.TrimRight(resourcePath, "/"), ttl)
}

func (s *Server) accessTTL(audience string) time.Duration {
	if audience != "" {
		if u, err := url.Parse(audience); err == nil {
			if v, ok := s.ttls.Load(strings.TrimRight(u.Path, "/")); ok {
				return v.(time.Duration)
			}
		}
	}
	return s.cfg.AccessTTL
}

// MustRegister is [Register] that panics on error.
func MustRegister(app core.App, cfg Config) *Server {
	s, err := Register(app, cfg)
	if err != nil {
		panic(err)
	}
	return s
}

// Register adds the OAuth server to app: its collections (on bootstrap), endpoints and pages (on serve), oauth/v1,
// and on a *pocketbase.PocketBase the `oauth clients` command. The app also needs a provider of api-tokens/v1 and
// api-tokens.issue/v1 (ext/api-tokens): the access tokens it issues are API tokens. Call it before app.Start(), or
// from an extension's Register (as [Extension] does).
func Register(app core.App, cfg Config) (*Server, error) {
	// the sign-in pages, themable with `pocketone template eject oauth` (templates/v1)
	templatesv1.Add(app, TemplateSet, oauthTemplates())
	if cfg.AccessTTL <= 0 {
		cfg.AccessTTL = 30 * 24 * time.Hour
	}
	if cfg.RefreshTTL <= 0 {
		cfg.RefreshTTL = 180 * 24 * time.Hour
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.CIMDHosts == nil {
		cfg.CIMDHosts = []string{"claude.ai", "claude.com"}
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	}
	s := &Server{app: app, cfg: cfg, limiter: newLimiter(10, 5*time.Minute)}
	s.dcr.Store(cfg.DynamicRegistration)
	app.Store().Set(oauthStoreKey, s)
	oauthv1.Contract.ProvideDefault(app, s) // its routes under /api/_c/oauth/v1/; whoami lists it

	app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		return EnsureOAuthSchema(e.App)
	})
	// a revoked access token takes its refresh token with it (every way of deleting one), in the same transaction; one
	// that expired keeps it, since refreshing after the access token expires is what a refresh token is for. The
	// issuer is looked up after bootstrap, once the contracts are sealed: the standard set seals before bootstrap, and
	// an app that registers extensions one by one seals in a bootstrap hook, so this one is outermost (it runs its
	// part after every other hook's). Bootstrap, not serve: commands (`token revoke`) revoke tokens too.
	app.OnBootstrap().Bind(&hook.Handler[*core.BootstrapEvent]{
		Id:       "__oauthServerOnRevoke__",
		Priority: -1000,
		Func: func(e *core.BootstrapEvent) error {
			if err := e.Next(); err != nil {
				return err
			}
			is, ok := issuev1.Contract.Of(e.App)
			if !ok {
				return errors.New("oauth-server: no provider of api-tokens.issue/v1 (turn on api-tokens, or turn oauth-server off)")
			}
			is.OnRevoke(func(tx core.App, tokenID string) error {
				_, err := tx.NonconcurrentDB().Delete(CodesCollection, dbx.HashExp{"kind": KindRefresh, "token_id": tokenID}).Execute()
				return err
			})
			return nil
		},
	})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		s.router = se.Router
		s.bindRoutes(se)
		return se.Next()
	})
	app.Cron().MustAdd("__pbOAuthCleanup__", "*/30 * * * *", func() {
		if err := s.deleteExpired(); err != nil {
			app.Logger().Warn("oauth-server: cleanup", "error", err)
		}
	})
	if pb, ok := app.(*pocketbase.PocketBase); ok {
		pb.RootCmd.AddCommand(NewOAuthCommand(s))
	}
	return s, nil
}

// For returns the OAuth server registered on app, or nil.
func For(app core.App) *Server {
	s, _ := app.Store().Get(oauthStoreKey).(*Server)
	return s
}

// tokens is the app's API tokens (api-tokens/v1): scopes, and checking a token.
func (s *Server) tokens() apitokensv1.Issuer { return apitokensv1.Contract.Must(s.app) }

// issuer issues and revokes the access tokens (api-tokens.issue/v1).
func (s *Server) issuer() issuev1.Issuer { return issuev1.Contract.Must(s.app) }

// EnableDynamicRegistration turns on POST /oauth/register (e.g. ext/mcp does when it registers).
func (s *Server) EnableDynamicRegistration() { s.dcr.Store(true) }

// OfflineAccess is accepted in scope requests (clients ask for it to get refresh tokens, which this server always
// issues); it isn't stored on
const OfflineAccess = apitokensv1.OfflineAccess

// allows: c is an auth collection whose records may sign in (Config.Collections, or any auth collection by default).
func (s *Server) allows(c *core.Collection) bool {
	return c != nil && c.IsAuth() && (len(s.cfg.Collections) == 0 || slices.Contains(s.cfg.Collections, c.Name))
}

// key returns the server's HMAC key (generated once, kept in the app's key-value store).
func (s *Server) key() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secret != nil {
		return s.secret
	}
	var stored struct {
		Secret string `json:"secret"`
	}
	if err := kvv1.MoveParamOnce(s.app, legacyParam, keyName); err != nil {
		s.app.Logger().Error("oauth-server: move key", "error", err)
	}
	if _, err := kvv1.Get(s.app, keyName, &stored); err != nil {
		// never replace a key we couldn't read: sign with a throwaway one this time and read again on the next call
		s.app.Logger().Error("oauth-server: read key", "error", err)
		return []byte(security.RandomString(48))
	}
	if stored.Secret == "" {
		stored.Secret = security.RandomString(48)
		if err := kvv1.Set(s.app, keyName, stored); err != nil {
			s.app.Logger().Error("oauth-server: save key", "error", err)
		}
	}
	s.secret = []byte(stored.Secret)
	return s.secret
}

func (s *Server) sign(parts ...string) string {
	m := hmac.New(sha256.New, s.key())
	m.Write([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(m.Sum(nil))
}

func oauthHashSecret(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:])
}

// ScopeInfo is a scope as the consent page shows it.
type ScopeInfo struct {
	Name        string
	Description string
	// Checked: on the consent page, the scope's box starts ticked (the client asked for it).
	Checked bool
}

// resolveScopes checks a space-separated scope request against the registered scopes. With an owner collection,
// scopes it may not hold are left out. Empty: full rights.
func (s *Server) resolveScopes(raw string, owner *core.Collection) ([]ScopeInfo, error) {
	registered := map[string]apitokensv1.Scope{}
	for _, sc := range s.tokens().Scopes() {
		registered[sc.Name] = sc
	}
	var out []ScopeInfo
	seen := map[string]bool{}
	for _, field := range strings.Fields(raw) {
		name, value := granttypesv1.SplitScope(field)
		name = strings.ToLower(name)
		full := granttypesv1.JoinScope(name, value)
		if seen[full] || name == OfflineAccess {
			continue
		}
		seen[full] = true
		sc, ok := registered[name]
		if !ok {
			return nil, fmt.Errorf("unknown scope %q", name)
		}
		if owner != nil && len(sc.Collections) > 0 && !slices.Contains(sc.Collections, owner.Name) {
			// the client can't know which account type signs in: leave out what this one can't hold (RFC 6749
			// 3.3 lets the server grant less), rather than bounce the client with invalid_scope on every try
			continue
		}
		desc := sc.Description
		if strings.Contains(field, granttypesv1.ScopeValueSep) {
			// the value itself is checked when the token is created (Values.Check needs the account)
			if sc.Values == nil || !granttypesv1.ValidScopeValue(value) {
				return nil, fmt.Errorf("invalid scope %q", field)
			}
			desc += " (only " + value + ")"
		}
		out = append(out, ScopeInfo{Name: full, Description: desc})
	}
	return out, nil
}

// scopeChoices are the scopes the consent page lets the user pick from: the ones the client asked for (ticked), then
// every other registered scope the account may hold: an app scope its collection may hold, and a contract scope
// ([Scope.Infrastructure]) when the app's policy grants it to the account (extkit.GrantsOf), so a user is never offered
// what they couldn't use. Superusers hold every contract scope, so they aren't listed for them: a client that needs
// one asks for it.
func (s *Server) scopeChoices(ctx context.Context, requested []ScopeInfo, user *core.Record) []ScopeInfo {
	var owner *core.Collection
	var held extkit.Grants
	if user != nil {
		owner = user.Collection()
		if !user.IsSuperuser() {
			held, _ = extkit.GrantsOf(ctx, s.app, extkit.Auth{Kind: "record", ID: user.Id, Collection: owner.Name, RecordID: user.Id})
		}
	}
	out := make([]ScopeInfo, 0, len(requested))
	seen := map[string]bool{}
	for _, r := range requested {
		r.Checked = true
		out = append(out, r)
		seen[r.Name] = true
	}
	for _, sc := range s.tokens().Scopes() {
		if seen[sc.Name] {
			continue
		}
		if sc.Infrastructure() {
			if ok, _ := held.Allows(sc.Name, false); !ok {
				continue
			}
		}
		if owner != nil && len(sc.Collections) > 0 && !slices.Contains(sc.Collections, owner.Name) {
			continue
		}
		out = append(out, ScopeInfo{Name: sc.Name, Description: sc.Description})
	}
	return out
}

// chosenScopes reads the consent form: "access" is "full" (no scopes: the account's full rights) or "limited" with
// the ticked "grant" boxes, each one of choices. A form without "access" (a custom page that offers no choice)
// grants what the client asked for.
func chosenScopes(e *core.RequestEvent, requested, choices []ScopeInfo) ([]ScopeInfo, error) {
	switch e.Request.PostFormValue("access") {
	case "":
		return requested, nil
	case "full":
		return nil, nil
	case "limited":
		var out []ScopeInfo
		for _, name := range e.Request.PostForm["grant"] {
			i := slices.IndexFunc(choices, func(c ScopeInfo) bool { return c.Name == name })
			if i < 0 {
				return nil, fmt.Errorf("unknown scope %q", name)
			}
			if !slices.ContainsFunc(out, func(c ScopeInfo) bool { return c.Name == name }) {
				out = append(out, choices[i])
			}
		}
		if len(out) == 0 {
			return nil, errors.New("Tick at least one permission, or choose Full access.")
		}
		return out, nil
	}
	return nil, errors.New("unknown access choice")
}

func scopeNames(in []ScopeInfo) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, s.Name)
	}
	return out
}

// limiter counts failed sign-ins per key (IP) in a window.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *limiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key)) >= l.max
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits[key] = append(l.recent(key), time.Now())
	if len(l.hits) > 10000 {
		clear(l.hits)
	}
}

func (l *limiter) recent(key string) []time.Time {
	cut := time.Now().Add(-l.window)
	h := l.hits[key]
	i := 0
	for i < len(h) && h[i].Before(cut) {
		i++
	}
	return h[i:]
}
