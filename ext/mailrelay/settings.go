package mailrelay

import (
	"context"
	"encoding/json"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
)

// Status is the relay as one app sees it: its read-only settings/v1 section (`?extension=mailrelay`), on
// Settings → Extensions → Mail Relay.
type Status struct {
	// Active is true when this instance's mail goes through the relay (SMTP off and sending allowed for it).
	// Send is false when the instance's `send: false` refuses its mail.
	Active    bool   `json:"active"`
	Send      bool   `json:"send"`
	Address   string `json:"address"`
	PerMinute int    `json:"perMinute"`
	Daily     int    `json:"daily"`
	SentToday int    `json:"sentToday"`
}

func (r *appRelay) status(app core.App) Status {
	l := r.limits
	return Status{
		Active:    l.send && !app.Settings().SMTP.Enabled,
		Send:      l.send,
		Address:   r.Address(r.id),
		PerMinute: l.perMinute,
		Daily:     l.daily,
		SentToday: r.sentToday(r.id),
	}
}

// relaySection is the relay's settings/v1 section: read-only, the host sets it.
type relaySection struct{ r *appRelay }

func (s relaySection) Info() settingsv1.Info {
	where := "While SMTP is off, this app's mail goes through the host. To use your own mail server instead, turn on SMTP in Settings → Mail settings."
	if !s.r.limits.send {
		where = "The host doesn't send mail for this app. To send mail, turn on SMTP in Settings → Mail settings."
	}
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Mail Relay",
		Description: where,
		Fields: []settingsv1.Field{
			{Key: "send", Label: "Send this app's mail while SMTP is off", Type: settingsv1.FieldBool},
			{Key: "address", Label: "Sends as", Type: settingsv1.FieldText},
			{Key: "perMinute", Label: "Messages per minute, at most", Type: settingsv1.FieldNumber},
			{Key: "daily", Label: "Messages per day, at most", Type: settingsv1.FieldNumber},
			{Key: "sentToday", Label: "Sent today", Type: settingsv1.FieldNumber},
		},
	}
}

// Notices implements settingsv1.Noticer: while SMTP is off, mail doesn't go where PocketBase's page says.
func (s relaySection) Notices(context.Context) ([]settingsv1.Notice, error) {
	if s.r.app.Settings().SMTP.Enabled {
		return nil, nil
	}
	text := "While SMTP is off, this app's mail goes through the host."
	if !s.r.limits.send {
		text = "The host doesn't send mail for this app. Turn on SMTP to send mail."
	}
	return []settingsv1.Notice{{Page: settingsv1.PageMail, Text: text}}, nil
}

func (s relaySection) Get(context.Context) (json.RawMessage, error) {
	return json.Marshal(s.r.status(s.r.app))
}
