package superdash_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/superdash/superdashtest"
)

const parts = "/_/backups/upload/parts"

type partsAnswer struct {
	status   int
	ID       string `json:"id"`
	Part     int    `json:"part"`
	Received int    `json:"received"`
	Done     bool   `json:"done"`
	Message  string `json:"message"`
}

func askParts(s *superdashtest.Site, method, query string, body []byte, as func(*http.Request)) partsAnswer {
	s.T.Helper()
	return askPartsAt(s, parts, method, query, body, as)
}

func askPartsAt(s *superdashtest.Site, path, method, query string, body []byte, as func(*http.Request)) partsAnswer {
	s.T.Helper()
	req := httptest.NewRequest(method, path+query, bytes.NewReader(body))
	if as != nil {
		as(req)
	}
	rec := httptest.NewRecorder()
	s.Handler.ServeHTTP(rec, req)
	a := partsAnswer{status: rec.Code}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
			s.T.Fatal(err)
		}
	}
	return a
}

func startParts(s *superdashtest.Site, name string, size int, as func(*http.Request)) partsAnswer {
	s.T.Helper()
	return askParts(s, "POST", "", fmt.Appendf(nil, `{"name":%q,"size":%d}`, name, size), as)
}

// savedParts waits until the app has saved an upload, or refused it.
func savedParts(s *superdashtest.Site, id string, as func(*http.Request)) partsAnswer {
	s.T.Helper()
	for range 300 {
		if a := askParts(s, "GET", "?id="+id, nil, as); a.status != 200 || a.Done || a.Message != "" {
			return a
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.T.Fatal("not saved after 30 s")
	return partsAnswer{}
}

func partFiles(s *superdashtest.Site) []string {
	s.T.Helper()
	left, err := filepath.Glob(filepath.Join(s.App.DataDir(), core.LocalTempDirName, "superdash_upload_*"))
	if err != nil {
		s.T.Fatal(err)
	}
	return left
}

func TestUploadInParts(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/backups/upload", super, 200, []string{` data-upload="` + parts + `">`, "<div data-progress hidden><progress", `src="/_/upload.`}, nil)

	var file bytes.Buffer
	w := zip.NewWriter(&file)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "data.db", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write(bytes.Repeat([]byte("0123456789abcdef"), 40<<16))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	b := file.Bytes()

	up := startParts(s, "@in parts.zip", len(b), super)
	if up.status != 200 || up.ID == "" || up.Part != 32<<20 {
		t.Fatalf("start: %+v", up)
	}
	at := func(offset int) string { return fmt.Sprintf("?id=%s&offset=%d", up.ID, offset) }
	if a := askParts(s, "PUT", at(up.Part), b[up.Part:], super); a.status != 409 || a.Received != 0 {
		t.Errorf("the second part first: %+v", a)
	}
	for name, part := range map[string][]byte{"cut off": b[:1000], "too long": b[:up.Part+1]} {
		if a := askParts(s, "PUT", at(0), part, super); a.status != 400 {
			t.Errorf("a part %s: %+v", name, a)
		}
	}
	if a := askParts(s, "PUT", at(0), b[:up.Part], super); a.status != 200 || a.Received != up.Part {
		t.Fatalf("the first part: %+v", a)
	}
	if a := askParts(s, "PUT", at(0), b[:up.Part], super); a.status != 409 || a.Received != up.Part {
		t.Errorf("the first part again: %+v", a)
	}
	if a := askParts(s, "PUT", at(up.Part), b[up.Part:], super); a.status != 200 || a.Received != len(b) {
		t.Fatalf("the last part: %+v", a)
	}
	if a := savedParts(s, up.ID, super); !a.Done {
		t.Fatalf("saving: %+v", a)
	}
	fsys, err := s.App.NewBackupsFilesystem()
	if err != nil {
		t.Fatal(err)
	}
	defer fsys.Close()
	r, err := fsys.GetReader("@in parts.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got, err := io.ReadAll(r); err != nil || !bytes.Equal(got, b) {
		t.Errorf("the backup has %d bytes (%v), and they should be the %d sent", len(got), err, len(b))
	}
	if left := partFiles(s); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}

	// refused: a name that's taken, before anything is sent, and what isn't a zip, by PocketBase
	if a := startParts(s, "@in parts.zip", 10, super); a.status != 400 || a.Message != "There is a backup with this name." {
		t.Errorf("a taken name: %+v", a)
	}
	for _, name := range []string{"", "..", "../x.zip", "a/b.zip"} {
		if a := startParts(s, name, 10, super); a.status != 400 {
			t.Errorf("the name %q: %+v", name, a)
		}
	}
	text := startParts(s, "text.zip", 4, super)
	askParts(s, "PUT", "?id="+text.ID+"&offset=0", []byte("text"), super)
	if a := savedParts(s, text.ID, super); a.Done || a.Message == "" {
		t.Errorf("not a zip: %+v", a)
	}
	if keys := backupKeys(s); !slices.Equal(keys, []string{"@in parts.zip"}) {
		t.Errorf("backups: %v", keys)
	}

	// given up
	gone := startParts(s, "gone.zip", 10, super)
	if left := partFiles(s); len(left) != 1 {
		t.Errorf("under way: %v", left)
	}
	if a := askParts(s, "DELETE", "?id="+gone.ID, nil, super); a.status != 204 {
		t.Errorf("giving up: %+v", a)
	}
	if a := askParts(s, "PUT", "?id="+gone.ID+"&offset=0", make([]byte, 10), super); a.status != 404 || len(partFiles(s)) != 0 {
		t.Errorf("given up: %+v, %v", a, partFiles(s))
	}

	// only for superusers, and not from another site
	mine := startParts(s, "mine.zip", 10, super)
	user := s.SignedIn(devusers.UserEmail)
	for name, as := range map[string]func(*http.Request){"a user": user, "nobody": nil, "another site": func(r *http.Request) { super(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }} {
		if a := startParts(s, "theirs.zip", 10, as); a.status != 401 && a.status != 403 {
			t.Errorf("%s started one: %+v", name, a)
		}
		if a := askParts(s, "PUT", "?id="+mine.ID+"&offset=0", make([]byte, 10), as); a.status != 401 && a.status != 403 {
			t.Errorf("%s sent a part: %+v", name, a)
		}
	}
}

// What upload.js sends when parts and answers get lost. The browser here is only what it needs.
func TestUploadSendsPartsAgain(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	script, err := os.ReadFile("pages/upload.js")
	if err != nil {
		t.Fatal(err)
	}
	const browser = `
let document, answers, sent, went
const location = { assign: (to) => { went = to } }, window = {}, sessionStorage = { setItem() {} }
const addEventListener = () => {}, clearTimeout = () => {}
const setTimeout = (fn, ms) => { if (ms < 60e3) Promise.resolve().then(fn) }
const fetch = async (url, { method, headers }) => { sent.push([method, headers.Authorization].filter(Boolean).join(' ')) }
class XMLHttpRequest {
  upload = { addEventListener() {} }
  addEventListener(type, fn) { this.end = fn }
  setRequestHeader(name, value) { this.what += ' ' + name + ':' + value }
  open(method, url) { this.what = method + ' ' + (/offset=(\d+)/.exec(url)?.[1] ?? '') }
  send(body) {
    sent.push(this.what.replace('  ', ' ').trim() + (body?.size ? '+' + body.size : ''))
    const [status, text] = answers.shift()
    this.status = status
    this.responseText = typeof text === 'string' ? text : JSON.stringify(text ?? {})
    this.end()
  }
}
const node = () => ({ hidden: true, listeners: {}, addEventListener(type, fn) { this.listeners[type] = fn }, setAttribute() {}, removeAttribute() {}, remove() {}, querySelector: () => node() })
let token // the setup page's
const upload = async (...list) => {
  answers = [[200, { id: 'x', part: 32 }], ...list]; sent = []; went = ''
  let said = ''
  const file = { name: 'a.zip', size: 70, slice: (from, to) => ({ size: Math.min(to, 70) - from }) }
  const button = node(), input = Object.assign(node(), { files: [file] }), progress = node()
  const form = Object.assign(node(), { dataset: { upload: '/parts' }, before: (box) => { said = box.textContent }, querySelector: (q) => (q.startsWith('button') ? button : q === '[type=file]' ? input : q === '[name=token]' ? token : progress), append: (el) => { went += el.name + '=' + el.value }, submit: () => { went += input.disabled ? ' submitted' : ' submitted with the file' } })
  document = { createElement: node, querySelector: () => null, querySelectorAll: (q) => (q === '[data-upload]' ? [form] : []) }
  run()
  await form.listeners.submit({ preventDefault() {} })
  return [sent.join(' '), said.split('.')[0], went].join(' | ')
}
`
	var got string
	err = js.Run(s.App, func(rt js.Runtime) error {
		v, err := rt.Eval("var got; (async () => {"+browser+"\nfunction run() {"+string(script)+`}
const ok = (received) => [200, { received }], done = [200, { done: true }]
got = [
  await upload(ok(32), ok(64), ok(70), [200, { done: false, message: '' }], done),
  await upload([0], ok(32), [502, '<h1>'], [409, { received: 64 }], ok(70), [524, ''], done), // the second part arrived, its answer didn't
  await upload([0], [0], [0], [0], [0]),
  await upload([413, '<h1>']),
  await upload(ok(32), [404, { message: 'Gone. x' }]),
  await upload(ok(32), ok(64), ok(70), [200, { done: false, message: 'Not a zip.' }]),
  await (token = { value: 't' }, upload(ok(70), done)),
].join('\n')
})().catch((e) => { got = String(e) })`, "upload.js")
		if err == nil {
			v, err = rt.Eval("got", "got.js") // what awaits has run by the end of Eval
		}
		if err == nil {
			got = v.String()
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"POST PUT 0+32 PUT 32+32 PUT 64+6 GET GET DELETE |  | /_/backups/",
		"POST PUT 0+32 PUT 0+32 PUT 32+32 PUT 32+32 PUT 64+6 GET GET DELETE |  | /_/backups/",
		"POST PUT 0+32 PUT 0+32 PUT 0+32 PUT 0+32 PUT 0+32 DELETE | The connection to the app broke, and trying again didn't help | ",
		"POST PUT 0+32 DELETE | The server in front of the app refused a part of the file for its size | ",
		"POST PUT 0+32 PUT 32+32 DELETE | Gone | ",
		"POST PUT 0+32 PUT 32+32 PUT 64+6 GET DELETE | Not a zip | ",
		"POST Authorization:t PUT 0 Authorization:t+32 GET Authorization:t DELETE t |  | uploaded=a.zip submitted",
	}, "\n")
	if got != want {
		t.Errorf("sent\n%s\nwant\n%s", got, want)
	}
}
