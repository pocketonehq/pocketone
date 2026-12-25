package mailrelay

import (
	"context"
	"encoding/json"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
)

// Status is the relay as one app sees it: its read-only settings/v1 section (`?extension=mailrelay`).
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

// relaySection is the relay's settings/v1 section. It has no fields: the relay is the host's, and an instance's admins
// have nothing to set. The dashboard page shows its values.
type relaySection struct{ r *appRelay }

func (s relaySection) Info() settingsv1.Info {
	return settingsv1.Info{Extension: Name, Title: "Mail Relay", Description: "Where mail goes while SMTP is off; the host sets it."}
}

// Notices implements settingsv1.Noticer: while SMTP is off, mail doesn't go where PocketBase's page says.
func (s relaySection) Notices(context.Context) ([]settingsv1.Notice, error) {
	if s.r.app.Settings().SMTP.Enabled {
		return nil, nil
	}
	text := fmt.Sprintf("While SMTP is off, this app's mail is sent by the host as %s, up to %d messages a day.",
		s.r.Address(s.r.id), s.r.limits.daily)
	if !s.r.limits.send {
		text = "The host doesn't send mail for this app. Turn on SMTP to send mail."
	}
	return []settingsv1.Notice{{Page: settingsv1.PageMail, Text: text}}, nil
}

func (s relaySection) Get(context.Context) (json.RawMessage, error) {
	return json.Marshal(s.r.status(s.r.app))
}
