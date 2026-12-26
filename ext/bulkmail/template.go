package bulkmail

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Templates are deliberately small: {{path}} placeholders and {{if path}}…{{else}}…{{end}} blocks (with
// {{if !path}}), nothing else. Paths are dotted: record.name, campaign.name, email, unsubscribe_url, or a var.
// Values are HTML-escaped in HTML bodies and inserted as is in subjects and text bodies.

type tmplNode struct {
	text   string     // literal text (kind 0)
	path   string     // placeholder or condition path
	negate bool       // {{if !path}}
	kind   int        // 0 text, 1 placeholder, 2 if
	then   []tmplNode // if branch
	els    []tmplNode // else branch
}

var tagRe = regexp.MustCompile(`\{\{\s*(.*?)\s*\}\}`)

// parseTemplate parses src into nodes, or reports the first syntax error.
func parseTemplate(src string) ([]tmplNode, error) {
	type frame struct {
		node   *tmplNode
		inElse bool
	}
	var root []tmplNode
	var stack []*frame

	appendNode := func(n tmplNode) {
		if len(stack) == 0 {
			root = append(root, n)
			return
		}
		f := stack[len(stack)-1]
		if f.inElse {
			f.node.els = append(f.node.els, n)
		} else {
			f.node.then = append(f.node.then, n)
		}
	}

	pos := 0
	for _, m := range tagRe.FindAllStringSubmatchIndex(src, -1) {
		if m[0] > pos {
			appendNode(tmplNode{text: src[pos:m[0]]})
		}
		pos = m[1]
		tag := src[m[2]:m[3]]

		switch {
		case strings.HasPrefix(tag, "if "):
			cond := strings.TrimSpace(tag[3:])
			n := &tmplNode{kind: 2}
			if strings.HasPrefix(cond, "!") {
				n.negate = true
				cond = strings.TrimSpace(cond[1:])
			}
			if !validPath(cond) {
				return nil, fmt.Errorf("invalid condition %q", tag)
			}
			n.path = cond
			stack = append(stack, &frame{node: n})
		case tag == "else":
			if len(stack) == 0 || stack[len(stack)-1].inElse {
				return nil, fmt.Errorf("unexpected {{else}}")
			}
			stack[len(stack)-1].inElse = true
		case tag == "end":
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected {{end}}")
			}
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			appendNode(*f.node)
		default:
			if !validPath(tag) {
				return nil, fmt.Errorf("invalid placeholder {{%s}}", tag)
			}
			appendNode(tmplNode{kind: 1, path: tag})
		}
	}
	if len(stack) > 0 {
		return nil, fmt.Errorf("missing {{end}} for {{if %s}}", stack[len(stack)-1].node.path)
	}
	if pos < len(src) {
		appendNode(tmplNode{text: src[pos:]})
	}
	return root, nil
}

var pathRe = regexp.MustCompile(`^[A-Za-z_][\w]*(\.[A-Za-z_][\w]*)*$`)

func validPath(p string) bool { return pathRe.MatchString(p) }

// renderTemplate renders src with data. escape HTML-escapes placeholder values.
func renderTemplate(src string, data map[string]any, escape bool) (string, error) {
	nodes, err := parseTemplate(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	renderNodes(&b, nodes, data, escape)
	return b.String(), nil
}

func renderNodes(b *strings.Builder, nodes []tmplNode, data map[string]any, escape bool) {
	for _, n := range nodes {
		switch n.kind {
		case 0:
			b.WriteString(n.text)
		case 1:
			v := toString(lookup(data, n.path))
			if escape {
				v = html.EscapeString(v)
			}
			b.WriteString(v)
		case 2:
			if truthy(lookup(data, n.path)) != n.negate {
				renderNodes(b, n.then, data, escape)
			} else {
				renderNodes(b, n.els, data, escape)
			}
		}
	}
}

func lookup(data map[string]any, path string) any {
	var cur any = data
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		s := strings.TrimSpace(strings.ToLower(x))
		return s != "" && s != "0" && s != "false"
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	case []any:
		return len(x) > 0
	case []string:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return toString(v) != ""
}

func toString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case []string:
		return strings.Join(x, ", ")
	case types.JSONRaw: // json fields, and a view's expression columns: show the value, not its JSON
		var decoded any
		if len(x) == 0 || json.Unmarshal(x, &decoded) != nil {
			return x.String()
		}
		return toString(decoded)
	case fmt.Stringer:
		return x.String()
	}
	return fmt.Sprint(v)
}

var legacyVarRe = regexp.MustCompile(`\{\$(\w+)\}`)

// ConvertLegacyTemplate rewrites the legacy PocketHost mailer's {$var} placeholders to {{var}}.
func ConvertLegacyTemplate(src string) string {
	return legacyVarRe.ReplaceAllString(src, "{{$1}}")
}

// DefaultFooter is the footer every campaign message that isn't transactional ends with (CAN-SPAM and the Gmail/Yahoo
// bulk sender rules), unless pocketone.yaml (bulkmail.footer) or Settings → Mail → Bulk mail sets another.
// It's HTML in the campaign template syntax: {{unsubscribe_url}} and {{postal_address}} (both required), {{settings_url}},
// {{topic}}, {{email}} and the app's {{app_name}}. The text version of a message gets the same footer with each link
// written as "label: url". Its look is in the template (small and grey; links need their own color, since mail
// apps don't pass it down), so an edited footer controls its own.
const DefaultFooter = `<div style="color:#999;font-size:11px;line-height:1.5">` +
	`<a href="{{unsubscribe_url}}" style="color:#999">Unsubscribe</a> &middot; ` +
	`<a href="{{settings_url}}" style="color:#999">Settings</a><br>{{postal_address}}</div>`

// validateFooter checks a footer template: it must parse and carry the unsubscribe link and the postal address.
func validateFooter(src string) error {
	if _, err := parseTemplate(src); err != nil {
		return fmt.Errorf("footer: %w", err)
	}
	if !strings.Contains(strings.ReplaceAll(src, " ", ""), "{{unsubscribe_url}}") {
		return errors.New("footer: it must contain {{unsubscribe_url}}: bulk mail has to carry an unsubscribe link")
	}
	if !strings.Contains(strings.ReplaceAll(src, " ", ""), "{{postal_address}}") {
		return errors.New("footer: it must contain {{postal_address}}: bulk mail has to show your postal address")
	}
	return nil
}

// PreviewFooter renders a footer template (empty: the app's default) for a sample recipient of a sample topic, with
// the given postal address. The error says why the template can't be saved; the HTML and text are still filled in when
// it renders.
func (bm *BulkMail) PreviewFooter(src, postal string) (htmlOut, textOut string, err error) {
	if strings.TrimSpace(src) == "" {
		src = bm.defaultFooter()
	}
	const sample = "reader@example.com"
	topic := "Announcements"
	if topics, err := bm.Topics(); err == nil && len(topics) > 0 {
		topic = topics[0].GetString("name")
	}
	data := map[string]any{
		"email":           sample,
		"unsubscribe_url": bm.UnsubscribeURL(sample, ""),
		"settings_url":    bm.SettingsURL(sample),
		"topic":           topic,
		"app_name":        bm.app.Settings().Meta.AppName,
	}
	htmlOut, textOut, rerr := renderFooter(src, data, postal)
	if rerr != nil {
		return "", "", rerr
	}
	if verr := validateFooter(src); verr != nil {
		return htmlOut, textOut, verr
	}
	if strings.TrimSpace(postal) == "" {
		return htmlOut, textOut, errors.New("fill in Postal address: every campaign footer shows it, and nothing sends without it")
	}
	return htmlOut, textOut, nil
}

const postalMark = "\x00postal\x00"

// renderFooter renders a footer template for one message, as HTML (set apart from the body by a margin; the template
// styles itself) and as text. The postal address keeps its line breaks.
func renderFooter(src string, data map[string]any, postal string) (htmlOut, textOut string, err error) {
	d := make(map[string]any, len(data)+1)
	for k, v := range data {
		d[k] = v
	}
	postal = strings.TrimSpace(postal)
	if postal != "" {
		d["postal_address"] = postalMark
	} else {
		d["postal_address"] = ""
	}
	body, err := renderTemplate(src, d, true)
	if err != nil {
		return "", "", fmt.Errorf("footer: %w", err)
	}
	htmlBody := strings.ReplaceAll(body, postalMark, strings.ReplaceAll(html.EscapeString(postal), "\n", "<br>"))
	htmlOut = `<div style="margin-top:32px">` + htmlBody + `</div>`
	textBody := linkRe.ReplaceAllString(htmlBody, "$2: $1")
	textOut = "\n\n--\n" + htmlToText(textBody)
	return htmlOut, textOut, nil
}

var linkRe = regexp.MustCompile(`(?is)<a\s[^>]*href="([^"]*)"[^>]*>(.*?)</a>`)

var (
	htmlBreakRe = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>|</h[1-6]>|</li>`)
	htmlTagRe   = regexp.MustCompile(`(?s)<[^>]*>`)
	blankRe     = regexp.MustCompile(`\n{3,}`)
)

// htmlToText is a small fallback used when a campaign has no text body.
func htmlToText(s string) string {
	s = htmlBreakRe.ReplaceAllString(s, "\n")
	s = htmlTagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.TrimSpace(blankRe.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}
