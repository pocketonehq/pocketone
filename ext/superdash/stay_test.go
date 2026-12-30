package superdash_test

import (
	"os"
	"strings"
	"testing"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/superdash/superdashtest"
)

// A <button data-stay> named action sends its form to the page's address, and itself with it: without it the page would
// save. In a browser such a button hides its form's action property, which is then the button, and a disabled button isn't
// in the form's data. The browser here is only what superdash.js needs to start and to send a form.
func TestStayButtonNamedAction(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	script, err := os.ReadFile("pages/superdash.js")
	if err != nil {
		t.Fatal(err)
	}
	const browser = `
const sent = [], submits = []
const location = { hash: '', search: '', pathname: '/_/storage/' }
const sessionStorage = { removeItem() {} }, localStorage = sessionStorage
const window = {}
const document = { querySelector: () => null, querySelectorAll: () => [], getElementsByName: () => [] }
const addEventListener = (type, fn) => { if (type === 'submit') submits.push(fn) }
class FormData { constructor(form, button) { this.button = button.disabled ? 'left out' : button.value } }
class URLSearchParams { constructor(of) { this.button = of?.button } has() { return false } }
class DOMParser { parseFromString() { return { querySelector: () => null, body: { childNodes: [] } } } }
const fetch = async (to, { body }) => { sent.push([String(to), body.button]); return { text: async () => '' } }
const send = (attribute) => {
  const button = { value: 'test', disabled: false, matches: (q) => q === '[data-stay]', toString: () => '[object HTMLButtonElement]' }
  const target = { action: button, enctype: '', getAttribute: (name) => (name === 'action' ? attribute : null), querySelector: () => ({ replaceChildren() {} }) }
  for (const fn of submits) fn({ target, submitter: button, preventDefault() {} })
}
`
	var got string
	err = js.Run(s.App, func(rt js.Runtime) error {
		v, err := rt.Eval("(() => {"+browser+string(script)+"\nsend(null); send('/_/mail/test'); return JSON.stringify(sent)\n})()", "superdash.js")
		if err == nil {
			got = v.String()
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := `[["","test"],["/_/mail/test","test"]]`; got != want { // "" is the page's own address
		t.Errorf("sent %s, want %s", got, want)
	}

	// what the storage page's button is, so this stays about a real one
	super := s.SignedIn(devusers.SuperuserEmail)
	settings := s.App.Settings()
	settings.S3.Enabled, settings.S3.Endpoint, settings.S3.Bucket, settings.S3.Region, settings.S3.AccessKey, settings.S3.Secret = true, "http://127.0.0.1:1", "b", "r", "k", "s"
	if err := s.App.Save(settings); err != nil {
		t.Fatal(err)
	}
	if page := s.Page("/_/storage/", super, 200, nil, nil); !strings.Contains(page, `name="action" value="test" data-stay`) {
		t.Errorf("the test button:\n%s", page)
	}
}
