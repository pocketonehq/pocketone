package sessions

import (
	"context"
	"encoding/json"
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Limits caps simultaneous sessions per account. Zero leaves a platform unlimited.
type Limits struct {
	Web     int `json:"web"`
	Desktop int `json:"desktop"`
	Mobile  int `json:"mobile"`
}

// YAMLConfig distinguishes an explicit zero from an inherited limit.
type YAMLConfig struct {
	Enabled     *bool       `yaml:"enabled" doc:"On unless false."`
	Collections []string    `yaml:"collections" doc:"Managed auth collection names or IDs. Empty by default."`
	Limits      LimitFields `yaml:"limits" doc:"Concurrent logins on each platform."`
}

// LimitFields distinguishes omitted limits from explicit zeros.
type LimitFields struct {
	Web     *int `json:"web" yaml:"web" doc:"Web sessions per account. Zero is unlimited."`
	Desktop *int `json:"desktop" yaml:"desktop" doc:"Desktop sessions per account. Zero is unlimited."`
	Mobile  *int `json:"mobile" yaml:"mobile" doc:"Mobile sessions per account. Zero is unlimited."`
}

func (cfg Config) forApp(layers extkit.Config) (Config, error) {
	if y, found := Section.Get(); found {
		if y.Collections != nil {
			cfg.Collections = y.Collections
		}
		if y.Limits.Web != nil {
			cfg.Limits.Web = *y.Limits.Web
		}
		if y.Limits.Mobile != nil {
			cfg.Limits.Mobile = *y.Limits.Mobile
		}
		if y.Limits.Desktop != nil {
			cfg.Limits.Desktop = *y.Limits.Desktop
		}
	}
	cfg.Collections = slices.Clone(cfg.Collections)
	if err := layers.Decode(&cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Limits.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Section is the sessions section in pocketone.yaml.
var Section = extkit.NewSection(Name, YAMLConfig{}, "Manage interactive logins for selected auth collections.")

const settingsKey = "sessions/limits"

func (l Limits) validate() error {
	if min(l.Web, l.Desktop, l.Mobile) < 0 {
		return invalidLimits
	}
	return nil
}

var invalidLimits = &extkit.Error{Code: "invalid_limits", Status: 400, Message: "Provide non-negative integers for web, desktop and mobile."}

func (s *service) limits(app core.App) (Limits, error) {
	l := s.defaults
	_, err := kvv1.GetObject(app, settingsKey, &l)
	return l, err
}

func (*service) Info() settingsv1.Info {
	return settingsv1.Info{Extension: Name, Title: "Sessions", Description: "Concurrent logins per account. Zero is unlimited. A lower limit applies at the next login on that platform.",
		Fields: []settingsv1.Field{
			{Key: "web", Label: "Web", Type: settingsv1.FieldNumber},
			{Key: "desktop", Label: "Desktop", Type: settingsv1.FieldNumber},
			{Key: "mobile", Label: "Mobile", Type: settingsv1.FieldNumber},
		}}
}

func (s *service) Get(ctx context.Context) (json.RawMessage, error) {
	l, err := s.limits(extkit.AppFor(ctx, s.app))
	if err != nil {
		return nil, err
	}
	return json.Marshal(l)
}

func (s *service) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	var fields LimitFields
	if err := json.Unmarshal(values, &fields); err != nil || fields.Web == nil || fields.Desktop == nil || fields.Mobile == nil {
		return nil, invalidLimits
	}
	l := Limits{Web: *fields.Web, Desktop: *fields.Desktop, Mobile: *fields.Mobile}
	if err := l.validate(); err != nil {
		return nil, err
	}
	if err := kvv1.SetObject(extkit.AppFor(ctx, s.app), settingsKey, l); err != nil {
		return nil, err
	}
	return json.Marshal(l)
}
