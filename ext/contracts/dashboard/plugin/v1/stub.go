package pluginv1

import (
	"bytes"
	"html/template"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Stub is a plugin whose pages aren't built yet: each says what it will hold. It keeps a feature's place
// in the sidebar. For superusers only.
type Stub struct {
	Folder string // the plugin's Name
	Pages  []StubPage
}

// StubPage is one page of a [Stub], and its link.
type StubPage struct {
	Heading string // the sidebar heading it's under
	Order   int    // as [Section]'s
	Label   string // the link's text, and the page's title
	Path    string // as [Link]'s
	About   string // what the page is for, in one sentence
	Has     []string
	Now     string // optional: the address of the PocketBase screen that does it for now
}

var _ Plugin = Stub{}

var stubBody = template.Must(template.New("stub").Parse(`<p>{{.About}}</p>
<p><strong>This page isn't built yet.</strong> It will have:</p>
<ul>{{range .Has}}<li>{{.}}</li>{{end}}</ul>
{{if .Now}}<p>For now, use <a href="{{.Now}}">the page in PocketBase's dashboard</a>.</p>{{end}}
`))

// Name implements [Plugin].
func (s Stub) Name() string { return s.Folder }

// Menu implements [Plugin].
func (s Stub) Menu(e *core.RequestEvent) ([]Section, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	var out []Section
	for _, p := range s.Pages {
		if len(out) == 0 || out[len(out)-1].Heading != p.Heading || out[len(out)-1].Order != p.Order {
			out = append(out, Section{Heading: p.Heading, Order: p.Order})
		}
		last := &out[len(out)-1]
		last.Links = append(last.Links, Link{Label: p.Label, Path: p.Path})
	}
	return out, nil
}

// Page implements [Plugin].
func (s Stub) Page(e *core.RequestEvent, path string) (*Page, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	for _, p := range s.Pages {
		if p.Path == path {
			var b bytes.Buffer
			if err := stubBody.Execute(&b, p); err != nil {
				return nil, err
			}
			return &Page{Title: p.Label, Body: template.HTML(b.String())}, nil
		}
	}
	return nil, nil
}
