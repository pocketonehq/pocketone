package bulkmail

import (
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Bulk mail's unpublished API, at /api/_ext/bulkmail/: for its own dashboard pages, and nothing else.
// It changes with them, with no promise to anyone else; what others call is bulkmail/v1.

// footerInput is a footer to preview and the postal address to show in it.
type footerInput struct {
	Footer        string `json:"footer"`
	PostalAddress string `json:"postalAddress"`
}

// footerPreview is a rendered footer, as it ends the HTML and the text part of a message.
type footerPreview struct {
	HTML  string `json:"html"`
	Text  string `json:"text"`
	Error string `json:"error,omitempty"` // why the footer can't be saved (it's still rendered when it parses)
}

// templateInput is the mail template page's Preview and Send test: the template, the recipient to render for (a
// record {collection, id} or an address; empty: a stand-in), and where a test goes.
type templateInput struct {
	Template string         `json:"template"`
	About    any            `json:"about"`
	Vars     map[string]any `json:"vars"`
	To       string         `json:"to"`
}

func (bm *BulkMail) bindScreens(se *core.ServeEvent) {
	g := extkit.ExtRoutes(se, Name)
	// Settings → Mail → Bulk mail' status line: whether bounces and complaints reach the app (campaigns wait for it). It's status,
	// not a setting, so it isn't in the settings/v1 section.
	g.GET("/reporting", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		return bm.Reporting(e.Request.Context()), nil
	}))
	// Settings → Mail → Bulk mail' footer preview, before the footer is saved. An empty footer renders the default.
	g.POST("/preview-footer", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		var in footerInput
		if err := e.BindBody(&in); err != nil {
			return nil, bad(err)
		}
		h, t, err := bm.PreviewFooter(in.Footer, in.PostalAddress)
		out := footerPreview{HTML: h, Text: t}
		if err != nil {
			out.Error = err.Error()
		}
		return out, nil
	}))
	// the page that asks before a campaign starts or is canceled: how many people it's about
	g.GET("/reach", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		r, err := bm.reach(e.Request.URL.Query().Get("campaign"))
		if err != nil {
			return nil, bad(err)
		}
		return r, nil
	}))
	// the mail template page: Preview, Send test, and Cancel on a held or queued send
	g.POST("/templates/preview", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		var in templateInput
		if err := e.BindBody(&in); err != nil {
			return nil, bad(err)
		}
		msg, err := bm.PreviewTemplate(in.Template, in.About, in.Vars)
		if err != nil {
			return nil, bad(err)
		}
		return map[string]any{"to": msg.To[0].Address, "from": msg.From.String(), "subject": msg.Subject,
			"html": msg.HTML, "text": msg.Text, "headers": msg.Headers}, nil
	}))
	g.POST("/templates/test", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		var in templateInput
		if err := e.BindBody(&in); err != nil {
			return nil, bad(err)
		}
		to := in.To
		if to == "" && e.Auth != nil {
			to = e.Auth.Email()
		}
		if err := bm.TestTemplate(in.Template, to, in.About); err != nil {
			return nil, bad(err)
		}
		return map[string]any{"sent": true}, nil
	}))
	g.POST("/templates/cancel", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		var in struct {
			Send string `json:"send"`
		}
		if err := e.BindBody(&in); err != nil {
			return nil, bad(err)
		}
		row, err := bm.CancelTemplateSend(in.Send)
		if err != nil {
			return nil, bad(err)
		}
		return row, nil
	}))
}

// reach is what starting a campaign now would do.
type reach struct {
	Count      int       `json:"count"`       // addresses it would mail
	Suppressed int       `json:"suppressed"`  // matching addresses it would leave out
	Mailed     int       `json:"mailed"`      // matching addresses already in the run it would carry on with
	At         time.Time `json:"at,omitzero"` // when it would go out; left out: now
	Problem    string    `json:"problem"`     // why it can't start
}

func (bm *BulkMail) reach(id string) (reach, error) {
	var r reach
	c, err := bm.campaign(id)
	if err != nil {
		return r, err
	}
	if err := bm.validateCampaign(c); err != nil {
		r.Problem = err.Error()
	}
	if bm.cfg.Daily == NoBulkMail {
		r.Problem = errNotAllowed.Error()
	}
	runs, err := bm.runsOf(c.Id)
	if err != nil {
		return r, err
	}
	run := activeRun(runs)
	if run == nil && len(runs) > 0 {
		run = runs[len(runs)-1] // Start sends a finished campaign's last run to new matches
	}
	seen := map[string]bool{}
	if run != nil {
		if seen, err = bm.ledger(run); err != nil {
			return r, err
		}
	}
	if at := c.GetDateTime("scheduled_at").Time(); at.After(bm.cfg.Now()) && (run == nil || run.GetDateTime("started_at").IsZero()) {
		r.At = at
	}
	skip, err := bm.skipCheck(c.GetBool("transactional"), campaignTopic(c))
	if err != nil {
		return r, err
	}
	a, err := ParseAudience(c.Get("audience"))
	if err == nil {
		counted := map[string]bool{}
		err = bm.EachRecipient(a, func(m Recipient) error {
			e := NormalizeEmail(m.Email)
			if e == "" || counted[e] {
				return nil
			}
			counted[e] = true
			switch {
			case seen[e]:
				r.Mailed++
			case skip(e) != "":
				r.Suppressed++
			default:
				r.Count++
			}
			return nil
		})
	}
	if err != nil && r.Problem == "" { // an audience that can't be read
		r.Problem = err.Error()
	}
	return r, nil
}
