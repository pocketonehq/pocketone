package litestream

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

//go:embed ui
var uiFiles embed.FS

// UI returns the admin extension (main.js): the history and restore part of Settings → Extensions → Litestream. The
// form under it is rendered from the settings/v1 fields.
func UI() fs.FS {
	sub, _ := fs.Sub(uiFiles, "ui")
	return sub
}

// Litestream has no routes of its own: restores go through litestream/v1 and its S3 destination through settings/v1.
func (a *appHistory) onServe(se *core.ServeEvent) error {
	if err := a.attach(); err != nil {
		return err
	}
	se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: Name, FS: UI()})
	return se.Next()
}

// settingsSection is litestream's settings/v1 section: where its history goes (the app's own S3 bucket).
type settingsSection struct{ a *appHistory }

func (s settingsSection) Info() settingsv1.Info {
	return settingsv1.Info{Extension: Name, Title: "Litestream",
		Description: "Where the history is kept. Changing it starts the history again at the new place; what's stored at the old place stays there and isn't used for restores.",
		TestIf:      "enabled",
		Fields: []settingsv1.Field{
			{Key: "enabled", Label: "Keep the history in my own S3 bucket", Type: settingsv1.FieldBool, Help: "Off, it's kept in the server's storage or on its disk."},
			{Key: "endpoint", Label: "Endpoint", Type: settingsv1.FieldText, Placeholder: "https://s3.example.com", ShowIf: "enabled"},
			{Key: "bucket", Label: "Bucket", Type: settingsv1.FieldText, ShowIf: "enabled"},
			{Key: "region", Label: "Region", Type: settingsv1.FieldText, ShowIf: "enabled"},
			{Key: "accessKey", Label: "Access key", Type: settingsv1.FieldText, ShowIf: "enabled"},
			{Key: "secret", Label: "Secret", Type: settingsv1.FieldSecret, ShowIf: "enabled", OnRemove: "It can only be removed while Keep the history in my own S3 bucket is off."},
			{Key: "prefix", Label: "Key prefix", Type: settingsv1.FieldText, Placeholder: DefaultS3Prefix, ShowIf: "enabled"},
			{Key: "forcePathStyle", Label: "Force path-style addressing", Type: settingsv1.FieldBool, Help: "For MinIO and similar servers.", ShowIf: "enabled"},
		}}
}

func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	cur, err := LoadSettings(s.a.app)
	if err != nil {
		return nil, err
	}
	return json.Marshal(toPublic(cur))
}

func (s settingsSection) parse(values json.RawMessage) (Settings, error) {
	prev, err := LoadSettings(s.a.app)
	if err != nil {
		return Settings{}, err
	}
	var next Settings
	if err := json.Unmarshal(values, &next.S3); err != nil {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: "expected the S3 settings: " + err.Error(), Status: 400}
	}
	next.S3.Secret = settingsv1.Secret(values, "secret", next.S3.Secret, prev.S3.Secret)
	return next, nil
}

func (s settingsSection) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	next, err := s.parse(values)
	if err != nil {
		return nil, err
	}
	if err := SaveSettings(s.a.app, next); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: err.Error(), Status: 400}
	}
	// the history keeps going, now to the new destination (a fresh snapshot there)
	if err := s.a.reattach(); err != nil {
		return nil, &extkit.Error{Code: "reattach_failed", Message: "saved, but replication didn't restart: " + err.Error(), Status: 500}
	}
	return json.Marshal(toPublic(next))
}

func (s settingsSection) Test(_ context.Context, values json.RawMessage) error {
	next, err := s.parse(values)
	if err != nil {
		return err
	}
	return testS3(next.S3)
}
