// Package signupalert is an example extension with admin settings: it posts to a webhook when someone signs up.
package signupalert

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name.
const Name = "signup-alert"

// settingsName is where the settings live in the app's key-value store. The leading _ keeps them private to Go.
const settingsName = "_signup-alert/settings"

// Settings are what the app's superusers change, or what pocketone.yaml or a multisite host sets for them.
type Settings struct {
	On    bool   `json:"on" yaml:"on" doc:"Post to the webhook when someone signs up."`
	URL   string `json:"url" yaml:"url" doc:"The webhook. When it's set here, the dashboard shows the settings read-only."`
	Token string `json:"token" yaml:"token" doc:"Sent as a bearer token."`
}

// Section is `signup-alert:` in pocketone.yaml.
var Section = extkit.NewSection(Name, Settings{}, "Posts to a webhook when someone signs up.")

//go:embed ui
var uiFiles embed.FS

// Extension posts to a webhook when someone signs up.
type Extension struct{}

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{WorksWith: extkit.IDs("settings/v1", "kv/v1")}
}

// Register implements extkit.Extension.
func (*Extension) Register(app core.App, cfg extkit.Config) error {
	fixed, _ := Section.Get()                  // pocketone.yaml
	if err := cfg.Decode(&fixed); err != nil { // an instance's own settings on a multisite host
		return err
	}
	s := section{app: app, fixed: fixed}
	if fixed.URL != "" {
		settingsv1.Add(app, s) // no Save, so it's read-only
	} else {
		settingsv1.Add(app, editable{s})
	}

	app.OnRecordAfterCreateSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		id := e.Record.Id
		extkit.Go(app, Name, func(ctx context.Context) {
			cur, err := s.load()
			if err == nil && cur.On {
				err = post(ctx, cur, id)
			}
			if err != nil && ctx.Err() == nil {
				app.Logger().Warn("signup-alert: not sent", "error", err)
			}
		})
		return e.Next()
	})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		ui, _ := fs.Sub(uiFiles, "ui")
		se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: Name, FS: ui})
		return se.Next()
	})
	return nil
}

// section is the settings page. On its own it's read-only.
type section struct {
	app   core.App
	fixed Settings
}

func (section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Signup alert",
		Description: "Post to a webhook when someone signs up.",
		Fields: []settingsv1.Field{
			{Key: "on", Label: "Send an alert for each signup", Type: settingsv1.FieldBool},
			{Key: "url", Label: "Webhook URL", Type: settingsv1.FieldURL, Placeholder: "https://hooks.example.com/signups"},
			{Key: "token", Label: "Token", Type: settingsv1.FieldSecret,
				Help: "Sent as a bearer token. Changing the URL clears it."},
		},
	}
}

// load returns the settings in use.
func (s section) load() (Settings, error) {
	if s.fixed.URL != "" {
		return s.fixed, nil
	}
	cur := s.fixed // the defaults, until someone saves
	_, err := kvv1.Get(s.app, settingsName, &cur)
	return cur, err
}

func (s section) Get(context.Context) (json.RawMessage, error) {
	cur, err := s.load()
	if err != nil {
		return nil, err
	}
	return view(cur)
}

// view is the settings as the API returns them: whether there is a token, never the token.
func view(s Settings) (json.RawMessage, error) {
	return json.Marshal(map[string]any{"on": s.On, "url": s.URL, "token": "", "tokenSet": s.Token != ""})
}

// editable is the section with Save and Test.
type editable struct{ section }

func (s editable) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	saved, err := s.load()
	if err != nil {
		return nil, err
	}
	next, err := parse(values, saved)
	if err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: err.Error(), Status: http.StatusBadRequest}
	}
	if err := kvv1.Set(s.app, settingsName, next); err != nil {
		return nil, err
	}
	return view(next)
}

func (s editable) Test(ctx context.Context, values json.RawMessage) error {
	saved, err := s.load()
	if err != nil {
		return err
	}
	next, err := parse(values, saved)
	if err != nil {
		return err
	}
	if next.URL == "" {
		return errors.New("enter a webhook URL first")
	}
	return post(ctx, next, "test")
}

// parse checks submitted settings. An empty token keeps the saved one and null removes it, unless the URL changed: the
// saved token was meant for the old address.
func parse(values json.RawMessage, saved Settings) (Settings, error) {
	var next Settings
	if err := json.Unmarshal(values, &next); err != nil {
		return next, errors.New(`expected {"on": true, "url": "https://...", "token": ""}`)
	}
	next.URL = strings.TrimSpace(next.URL)
	if u, err := url.Parse(next.URL); next.URL != "" && (err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "") {
		return next, errors.New("the webhook URL must be an http(s) address, such as https://hooks.example.com/signups")
	}
	if next.On && next.URL == "" {
		return next, errors.New("enter a webhook URL to send alerts to")
	}
	if next.URL == saved.URL {
		next.Token = settingsv1.Secret(values, "token", next.Token, saved.Token)
	}
	return next, nil
}

// post sends one alert.
func post(ctx context.Context, s Settings, user string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	body, err := json.Marshal(map[string]string{"event": "signup", "user": user})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("the webhook answered %s", res.Status)
	}
	return nil
}
