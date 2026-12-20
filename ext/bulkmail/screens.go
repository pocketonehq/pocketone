package bulkmail

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Bulk mail's unpublished API, at /api/_ext/bulkmail/: what its own dashboard screens call and nothing else does.
// It changes with ui/main.js, with no promise to anyone else; what others call is bulkmail/v1.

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
	// Mail → Settings' status line: whether bounces and complaints reach the app (campaigns wait for it). It's status,
	// not a setting, so it isn't in the settings/v1 section.
	g.GET("/reporting", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		return bm.Reporting(e.Request.Context()), nil
	}))
	// Mail → Settings' live footer preview, before the footer is saved. An empty footer renders the default.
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
