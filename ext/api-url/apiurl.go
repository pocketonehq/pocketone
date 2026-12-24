// Package apiurl is a PocketOne extension: it provides api-url/v1, one setting for the address this app's API is
// reached at, edited on Settings → Extensions → API URL.
package apiurl

import (
	"context"
	"encoding/json"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name.
const Name = "api-url"

// settingsName is where the setting lives in the app's key-value store.
const settingsName = "_api-url/settings"

// Extension provides api-url/v1.
type Extension struct{}

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (*Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("api-url/v1"),
		Defaults:   extkit.IDs("api-url/v1"),
		WorksWith:  extkit.IDs("settings/v1", "kv/v1"),
	}
}

// Register implements [extkit.Extension].
func (*Extension) Register(app core.App, _ extkit.Config) error {
	apiurlv1.Contract.ProvideDefault(app, address{app})
	settingsv1.Add(app, section{address{app}})
	return nil
}

type settings struct {
	APIURL string `json:"apiUrl"`
}

// address implements apiurlv1.Address.
type address struct{ app core.App }

func (a address) Get() (string, error) {
	var s settings
	_, err := kvv1.Get(a.app, settingsName, &s)
	return s.APIURL, err
}

func (a address) Adopt(own string) (bool, error) {
	var s settings
	saved, err := kvv1.Get(a.app, settingsName, &s)
	if err != nil {
		return false, err
	}
	if saved {
		return s.APIURL == own, nil
	}
	return true, kvv1.Set(a.app, settingsName, settings{APIURL: own})
}

type section struct{ address }

func (s section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "API URL",
		Description: "Extensions put this address in links and webhook addresses that have to reach this app, such as unsubscribe links in emails.",
		Fields: []settingsv1.Field{
			{Key: "apiUrl", Label: "API URL", Type: settingsv1.FieldURL, Placeholder: s.app.Settings().Meta.AppURL,
				Help: "Leave it empty when the Application URL reaches this app. Set it when that's a separate site: with the site at https://example.com and this app at https://api.example.com, enter https://api.example.com."},
		},
	}
}

func (s section) Get(context.Context) (json.RawMessage, error) {
	u, err := s.address.Get()
	if err != nil {
		return nil, err
	}
	return json.Marshal(settings{APIURL: u})
}

func (s section) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	var next settings
	if err := json.Unmarshal(values, &next); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: "invalid settings", Status: 400}
	}
	u, err := apiurlv1.Clean(next.APIURL)
	if err != nil {
		return nil, err
	}
	if err := kvv1.Set(s.app, settingsName, settings{APIURL: u}); err != nil {
		return nil, err
	}
	return s.Get(ctx)
}

// Notices implements settingsv1.Noticer: Settings → Application says which address extensions use, and the settings of
// each extension that uses it say what for.
func (s section) Notices(context.Context) ([]settingsv1.Notice, error) {
	u, err := s.address.Get()
	if err != nil {
		return nil, err
	}
	text := "Links and webhook addresses that reach this app start with the Application URL. If that's a separate site, set this app's own address."
	if u != "" {
		text = "Links and webhook addresses that reach this app start with " + u + ", not the Application URL."
	}
	out := []settingsv1.Notice{{Page: settingsv1.PageApplication, Text: text}}
	base, err := apiurlv1.Base(s.app)
	if err != nil {
		return nil, err
	}
	for _, use := range apiurlv1.Uses(s.app) {
		out = append(out, settingsv1.Notice{Page: settingsv1.PageOf(use.Extension), Text: use.Text + " " + base + "."})
	}
	return out, nil
}
