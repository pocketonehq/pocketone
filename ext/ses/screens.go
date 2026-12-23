package ses

import (
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// The extension's unpublished API, at /api/_ext/ses/: what the setup checklist on Settings → Extensions → Amazon SES
// (ui/main.js) calls and nothing else does. It changes with the checklist, with no promise to anyone else. The SNS endpoint is the
// mail.feedback.ses/v1 contract; whether reporting works is mail.feedback/v1's Status.

// checklist is the setup checklist and where it stands.
type checklist struct {
	Steps    []checklistStep `json:"steps"`
	Endpoint string          `json:"endpoint"`           // the URL to subscribe in SNS
	Verified string          `json:"verified,omitempty"` // when bounce reporting was last proven (RFC 3339), if it was
}

// checklistStep is one step of the checklist.
type checklistStep struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Body   []string `json:"body"`             // instructions, one paragraph each
	State  string   `json:"state"`            // done, todo, waiting or failed
	Detail string   `json:"detail"`           // how it stands, such as "Confirmed Dec 5 (topic …)"
	Manual bool     `json:"manual"`           // the app can't check it: a superuser ticks it
	Action string   `json:"action,omitempty"` // the label of a button that runs it (the test), if any
}

func (s *SES) bindScreens(se *core.ServeEvent) {
	g := extkit.ExtRoutes(se, Name)
	g.GET("/setup", extkit.ExtJSON(func(*core.RequestEvent) (any, error) { return s.Setup() }))
	// Send test bounce: mails SES's bounce simulator through the app's mail settings; its bounce verifies reporting.
	g.POST("/test", extkit.ExtJSON(func(*core.RequestEvent) (any, error) {
		if err := s.SendTest(); err != nil {
			return nil, badRequest(err)
		}
		return s.Setup()
	}))
	// Tick or untick a step done in the AWS console.
	g.POST("/tick", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		var in struct {
			Step string `json:"step"`
			Done bool   `json:"done"`
		}
		if err := e.BindBody(&in); err != nil {
			return nil, badRequest(err)
		}
		if err := s.Tick(in.Step, in.Done); err != nil {
			return nil, badRequest(err)
		}
		return s.Setup()
	}))
}

func badRequest(err error) error {
	return &extkit.Error{Code: "bad_request", Message: err.Error(), Status: http.StatusBadRequest}
}
