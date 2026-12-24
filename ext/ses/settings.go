package ses

import (
	"context"
	"encoding/json"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// settingsName is where the settings live in the app's key-value store.
const settingsName = "_ses/settings"

// endpointPath is mail.feedback.ses/v1's SNS operation.
const endpointPath = "/api/_c/mail.feedback.ses/v1/sns"

// Settings are the extension's settings, edited on Settings → Extensions → Amazon SES.
type Settings struct {
	// TopicARNs, when set, limits the endpoint to these SNS topics (comma or space separated).
	TopicARNs string `json:"topicArns"`
}

func (st Settings) topics() []string {
	return strings.Fields(strings.ReplaceAll(st.TopicARNs, ",", " "))
}

func load(app core.App) (Settings, error) {
	var st Settings
	if _, err := kvv1.Get(app, settingsName, &st); err != nil {
		return Settings{}, err
	}
	return st, nil
}

type section struct{ s *SES }

func (x section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Amazon SES",
		Description: "Bounces and complaints from Amazon SES. Subscribe the endpoint below to the SNS topic your SES identity sends them to, and turn on Include original headers for the identity's notifications.",
		Fields: []settingsv1.Field{
			{Key: "endpoint", Label: "SNS endpoint", Type: settingsv1.FieldReadOnly,
				Help: "An HTTPS subscription to this URL is confirmed automatically. Signatures are verified.",
				Link: x.s.apiURLLink()},
			{Key: "topicArns", Label: "Allowed SNS topic ARNs", Type: settingsv1.FieldText,
				Placeholder: "arn:aws:sns:us-east-1:123456789012:ses-feedback",
				Help:        "Comma separated. Empty accepts any topic whose deliveries SNS signed."},
		},
	}
}

// apiURLLink leads to the app's API URL setting, when the app has it.
func (s *SES) apiURLLink() *settingsv1.Link {
	if _, ok := apiurlv1.Contract.Of(s.app); !ok {
		return nil
	}
	return &settingsv1.Link{Text: "Change the app's API URL", Href: apiurlv1.SettingsPage}
}

// Notices implements settingsv1.Noticer: an app that sends through SES needs bounce reporting set up.
func (x section) Notices(ctx context.Context) ([]settingsv1.Notice, error) {
	st, err := x.s.Status(ctx)
	if err != nil || !st.Carries {
		return nil, err
	}
	text := "Bounce reporting isn't set up yet."
	if !st.Verified.IsZero() {
		text = "Bounce reporting works."
	}
	return []settingsv1.Notice{{Page: settingsv1.PageMail, Text: text}}, nil
}

func (x section) view(st Settings) (json.RawMessage, error) {
	base, err := apiurlv1.Base(x.s.app)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{
		"endpoint":  base + endpointPath,
		"topicArns": st.TopicARNs,
	})
}

func (x section) Get(context.Context) (json.RawMessage, error) {
	st, err := load(x.s.app)
	if err != nil {
		return nil, err
	}
	return x.view(st)
}

func (x section) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	var st Settings
	if err := json.Unmarshal(values, &st); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: "invalid settings", Status: 400}
	}
	st.TopicARNs = strings.Join(st.topics(), ", ")
	for _, t := range st.topics() {
		if !strings.HasPrefix(t, "arn:aws") || strings.Count(t, ":") != 5 {
			return nil, &extkit.Error{Code: "bad_request", Message: t + " isn't an SNS topic ARN (arn:aws:sns:<region>:<account>:<topic>)", Status: 400}
		}
	}
	if err := kvv1.Set(x.s.app, settingsName, st); err != nil {
		return nil, err
	}
	return x.view(st)
}

// moveAPIURL hands the address these settings used to hold to the app's API URL setting.
func (s *SES) moveAPIURL() error {
	var old struct {
		APIURL string `json:"apiUrl"`
	}
	if _, err := kvv1.Get(s.app, settingsName, &old); err != nil {
		return err
	}
	if moved, err := apiurlv1.Move(s.app, Name, old.APIURL); err != nil || !moved {
		return err
	}
	st, err := load(s.app)
	if err != nil {
		return err
	}
	return kvv1.Set(s.app, settingsName, st)
}
