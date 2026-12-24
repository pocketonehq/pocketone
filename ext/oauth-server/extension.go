package oauthserver

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's key in pocketone.yaml and under a Pocker instance's `extensions:`.
const Name = "oauth-server"

// Extension is the OAuth server as a PocketOne extension, a member of ext/standard's set. It needs API tokens
// (api-tokens/v1 and api-tokens.issue/v1): with api-tokens off, it's off too. Turn it off on its own with
// `oauth-server: {enabled: false}` in pocketone.yaml, or `extensions: {oauth-server: {enabled: false}}` for a Pocker
// instance; MCP then accepts pasted tokens only. `collections: [...]` picks who may sign in. Reconfigure it on the set:
//
//	set.OAuthServer = oauthserver.New(oauthserver.Config{})
type Extension struct{ cfg Config }

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension. cfg holds the defaults for every app.
func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

// Name implements [extkit.Extension].
func (p *Extension) Name() string { return Name }

type settings struct {
	Collections []string `json:"collections"`
}

// Register implements [extkit.Extension].
func (p *Extension) Register(app core.App, layers extkit.Config) error {
	cfg := p.cfg
	var s settings
	if err := layers.Decode(&s); err != nil {
		return err
	}
	if len(s.Collections) > 0 {
		cfg.Collections = s.Collections
	}
	_, err := Register(app, cfg)
	return err
}

// Contracts implements [extkit.Declarer].
func (p *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("oauth/v1"),
		Requires:   extkit.IDs("api-tokens/v1", "api-tokens.issue/v1", "kv/v1"), // its access tokens are API tokens; its key is in kv
		WorksWith:  extkit.IDs("templates/v1"),                                  // its pages are a template set a project can eject
	}
}
