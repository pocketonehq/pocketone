package superdash_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

// onMail is kinds with a notice on the Mail page too.
type onMail struct{ *kinds }

func (o onMail) Contracts() extkit.Contracts {
	return extkit.Contracts{WorksWith: extkit.IDs("settings/v1")}
}
func (o onMail) Register(app core.App, _ extkit.Config) error {
	settingsv1.Add(app, o)
	return nil
}
func (o onMail) Info() settingsv1.Info {
	i := o.kinds.Info()
	i.Notices = append(i.Notices, settingsv1.Notice{Page: "mail", Text: "On <mail>."})
	return i
}

// The pages and their tabs are for superusers.
func TestSettingsPagesAreForSuperusers(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	user := s.SignedIn(devusers.UserEmail)
	for _, at := range []string{"/_/application/", "/_/application/requests", "/_/mail/", "/_/mail/test", "/_/storage/"} {
		s.Page(at, user, 404, nil, []string{`<form method="post">`, `<form method="post" class="settings"`, `<form method="post" data-unsaved>`, `<form method="post" id="requests"`})
		if res := s.Do("POST", at, url.Values{"was": {"x"}}, user); res.StatusCode != 404 {
			t.Errorf("post to %s: %d", at, res.StatusCode)
		}
	}
}

func TestApplication(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, settings.New(), &kinds{saved: json.RawMessage(`{}`)})
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/application/"
	s.Page(at, super, 200, []string{"Said &lt;here&gt;.", `<option value="#a3142a">`, `list="meta.accentColor-list"`}, []string{"On &lt;mail"})
	s.Saved(s.Do("POST", at, s.Form(at, super).With("meta.appName", `<b>"Shop`, "meta.appURL", "https://shop.example", "meta.accentColor", "#096d5c", "meta.hideControls", "on"), super))
	if m := s.App.Settings().Meta; m.AppName != `<b>"Shop` || m.AppURL != "https://shop.example" || m.AccentColor != "#096d5c" || !m.HideControls || m.SenderAddress == "" {
		t.Errorf("saved: %+v", m)
	}
	s.Page(at, super, 200, []string{`value="&lt;b&gt;&#34;Shop"`, `name="meta.hideControls" aria-describedby="meta.hideControls-help" checked`}, []string{"<b>\"Shop"})

	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("meta.accentColor", "#ffee00", "meta.appName", "Typed"), super), "Pick a darker one")
	if !strings.Contains(page, `value="Typed"`) || !strings.Contains(page, `value="#ffee00"`) {
		t.Errorf("lost what was typed:\n%s", page)
	}
	s.Refused(s.Do("POST", at, s.Form(at, super).With("meta.appURL", "not a url"), super), `id="meta.appURL-error"`)

	// an app without a color: the dashboard's own is shown, not black, and it isn't a change
	s.App.Settings().Meta.AccentColor = ""
	s.Page(at, super, 200, []string{`value="#1055c9" placeholder`}, nil)
	s.Saved(s.Do("POST", at, s.Form(at, super).With("meta.appName", "Shop"), super))
	if m := s.App.Settings().Meta; m.AppName != "Shop" || m.AccentColor != "" {
		t.Errorf("saved: %+v", m)
	}
}

// limits is the page's form with these rules in it: label, requests, seconds and audience of each.
func limits(f *superdashtest.Form, rules ...[4]string) *superdashtest.Form {
	for i, name := range []string{"label", "maxRequests", "duration", "audience"} {
		var values []string
		for _, r := range rules {
			values = append(values, r[i])
		}
		f.Set("rule."+name, values...)
	}
	return f
}

func TestRateLimits(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.App.Settings().RateLimits = core.RateLimitsConfig{Rules: []core.RateLimitRule{
		{Label: "/api/", MaxRequests: 300, Duration: 10}, {Label: "*:auth", MaxRequests: 2, Duration: 3}}}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/application/requests"
	form := func() *superdashtest.Form { return s.Form(at, super) }

	page := s.Page(at, super, 200, []string{`<option value="users:authWithPassword">`, `<option value="*:file">`, `<option value="demo1:file">`}, []string{`<option value="_superusers:`, `<option value="view1:create">`})
	inOrder(t, page, `value="*:auth"`, `value="/api/"`, "<template")

	// without JavaScript, the buttons send the form and nothing is saved
	page = s.Body(s.Do("POST", at, form().With("action", "add", "batch.timeout", "77"), super))
	if n := strings.Count(page[:strings.Index(page, "<template")], `name="rule.label"`); n != 3 || !strings.Contains(page, `value="77"`) || !strings.Contains(page, "aren't saved yet") {
		t.Errorf("%d rules after adding one:\n%s", n, page)
	}
	again := superdashtest.ReadForm(t, page)
	page = s.Body(s.Do("POST", at, again.With("remove", "0"), super))
	if got := superdashtest.ReadForm(t, page).Values["rule.label"]; !slices.Equal(got, []string{"/api/", ""}) {
		t.Errorf("rules after removing the first: %q", got)
	}
	if r := s.App.Settings().RateLimits.Rules; len(r) != 2 {
		t.Errorf("saved early: %v", r)
	}
	// the last rule turns the limits off, and the first turns them on, as PocketBase refuses to have them on without a rule
	f := limits(form(), [4]string{"/api/", "1", "1", ""})
	page = s.Body(s.Do("POST", at, f.With("remove", "0", "rateLimits.enabled", "on"), super))
	none := superdashtest.ReadForm(t, page)
	if none.Values.Has("rateLimits.enabled") || none.Values.Has("rule.label") {
		t.Errorf("after removing the only rule: %v", none.Values)
	}
	if v := superdashtest.ReadForm(t, s.Body(s.Do("POST", at, none.With("action", "add"), super))).Values; v.Get("rateLimits.enabled") != "on" || v.Get("rule.maxRequests") != "200" {
		t.Errorf("after adding the first rule: %v", v)
	}

	// saved in the order they apply
	rules := [][4]string{{"/api/", "300", "10", ""}, {"/api/files/", "9", "1", "@guest"}, {"POST /x", "5", "1", ""}, {"*:create", "20", "5", ""}, {"users:create", "1", "60", "@auth"}, {"/api/files", "8", "2", ""}}
	s.Saved(s.Do("POST", at, limits(form(), rules...).With("rateLimits.enabled", "on", "rateLimits.excludedIPs", "10.0.0.0/8\r\n192.0.2.7"), super))
	now := s.App.Settings().RateLimits
	var got []string
	for _, r := range now.Rules {
		got = append(got, r.Label)
	}
	if !now.Enabled || strings.Join(got, ",") != "users:create,*:create,POST /x,/api/files,/api/files/,/api/" || strings.Join(now.ExcludedIPs, ",") != "10.0.0.0/8,192.0.2.7" ||
		now.Rules[0] != (core.RateLimitRule{Label: "users:create", MaxRequests: 1, Duration: 60, Audience: "@auth"}) {
		t.Errorf("saved: %+v", now)
	}

	// refused, with each error where it belongs and what was typed kept
	page = s.Refused(s.Do("POST", at, limits(form(), [4]string{`<i>"`, "0", "7", ""}).With("rateLimits.enabled", "on", "rateLimits.excludedIPs", "10.0.0.1\r\nnope"), super), "nope: ")
	inOrder(t, page, `aria-invalid="true" required aria-label="Applies to" value="&lt;i&gt;&#34;"`, `<p class="wrong" id="rule-0-label-error">`, `aria-invalid="true" required aria-label="Requests" value="0"`, `name="rule.duration" required aria-label="Seconds" value="7"`, `id="rateLimits.excludedIPs-error"`)
	s.Refused(s.Do("POST", at, limits(form(), [4]string{"/a", "1", "1", ""}, [4]string{"/a", "2", "2", ""}).Values, super), "already exists")
	s.Refused(s.Do("POST", at, limits(form()).With("rateLimits.enabled", "on"), super), `<div role="alert">Cannot be blank.</div>`)

	// someone else saved meanwhile
	f = form()
	s.App.Settings().RateLimits.Rules[0].MaxRequests = 2
	page = s.Refused(s.Do("POST", at, f.With("batch.timeout", "9"), super), "Someone else changed this")
	s.Saved(s.Do("POST", at, superdashtest.ReadForm(t, page).Values, super))
	if now := s.App.Settings(); now.Batch.Timeout != 9 || now.RateLimits.Rules[0].MaxRequests != 1 {
		t.Errorf("saved the second time: %+v %+v", now.Batch, now.RateLimits)
	}
	s.Saved(s.Do("POST", at, limits(form()).Set("rateLimits.enabled").Values, super))
	if now := s.App.Settings().RateLimits; now.Enabled || len(now.Rules) != 0 {
		t.Errorf("every rule removed: %+v", now)
	}
}

func TestBatchAndAddresses(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/application/requests"
	s.Saved(s.Do("POST", at, s.Form(at, super).With("batch.enabled", "on", "batch.maxRequests", "12", "batch.timeout", "4", "batch.maxBodySize", "1000"), super))
	if b := s.App.Settings().Batch; b != (core.BatchConfig{Enabled: true, MaxRequests: 12, Timeout: 4, MaxBodySize: 1000}) {
		t.Errorf("saved: %+v", b)
	}
	s.Refused(s.Do("POST", at, s.Form(at, super).With("batch.maxRequests", ""), super), `id="batch.maxRequests-error"`)

	proxied := func(r *http.Request) { super(r); r.Header.Set("Fly-Client-IP", "203.0.113.9") }
	s.Page(at, super, 200, []string{"<strong>192.0.2.1</strong>", "without a proxy header"}, []string{"seems to be behind a proxy"})
	s.Page(at, proxied, 200, []string{"<strong>192.0.2.1</strong>", "<strong>Fly-Client-IP</strong>", "seems to be behind a proxy"}, nil)
	s.Saved(s.Do("POST", at, s.Form(at, super).With("trustedProxy.headers", "X-Other", "trustedProxy.useLeftmostIP", "on"), super))
	if p := s.App.Settings().TrustedProxy; !slices.Equal(p.Headers, []string{"X-Other"}) || !p.UseLeftmostIP {
		t.Errorf("saved: %+v", p)
	}
	s.Page(at, proxied, 200, []string{"don't include Fly-Client-IP"}, nil)
	s.Saved(s.Do("POST", at, s.Form(at, super).With("trustedProxy.headers", "Fly-Client-IP"), super))
	s.Page(at, proxied, 200, []string{"address as <strong>203.0.113.9</strong>", "Add yours, 203.0.113.9"}, []string{"don't include", "seems to be"})

	// limiting superusers asks first, about this very list
	page := s.Body(s.Do("POST", at, s.Form(at, super).With("superuserIPs", "192.0.2.0/24", "batch.timeout", "5"), super))
	f := superdashtest.ReadForm(t, page)
	_, confirm, _ := strings.Cut(page, `name="confirm" value="`)
	confirm, _, _ = strings.Cut(confirm, `"`)
	if !strings.Contains(page, "<strong>192.0.2.0/24</strong>. You're at <strong>192.0.2.1</strong>") || confirm == "" || len(s.App.Settings().SuperuserIPs) != 0 || f.Values.Get("batch.timeout") != "5" {
		t.Fatalf("didn't ask:\n%s", page)
	}
	if res := s.Do("POST", at, f.With("confirm", confirm, "superuserIPs", "10.1.1.1"), super); res.StatusCode != 200 || len(s.App.Settings().SuperuserIPs) != 0 {
		t.Errorf("a list changed since it was confirmed: %d", res.StatusCode)
	}
	s.Saved(s.Do("POST", at, f.With("confirm", confirm), super))
	if now := s.App.Settings(); !slices.Equal(now.SuperuserIPs, []string{"192.0.2.0/24"}) || now.Batch.Timeout != 5 {
		t.Errorf("saved: %v %+v", now.SuperuserIPs, now.Batch)
	}
	s.Refused(s.Do("POST", at, f.With("confirm", confirm), super), "Someone else changed this")
	s.Saved(s.Do("POST", at, s.Form(at, super).With("superuserIPs", ""), super)) // no question to remove it
	if ips := s.App.Settings().SuperuserIPs; len(ips) != 0 {
		t.Errorf("still limited: %v", ips)
	}
}

func TestMail(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, settings.New(), onMail{&kinds{saved: json.RawMessage(`{}`)}})
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/mail/"
	s.Page(at, super, 200, []string{"On &lt;mail&gt;.", `<a class="button" href="/_/mail/test" data-panel>`}, []string{"Said"})
	s.Saved(s.Do("POST", at, s.Form(at, super).With("meta.senderName", "Shop", "meta.senderAddress", "shop@example.com", "smtp.enabled", "on", "smtp.host", "mail.example.com",
		"smtp.port", "465", "smtp.username", "me", "smtp.password", "hush", "smtp.tls", "on", "smtp.authMethod", "LOGIN", "smtp.localName", "shop.example"), super))
	now := s.App.Settings()
	if c := now.SMTP; !c.Enabled || c.Host != "mail.example.com" || c.Port != 465 || c.Username != "me" || c.Password != "hush" || !c.TLS || c.AuthMethod != "LOGIN" || c.LocalName != "shop.example" ||
		now.Meta.SenderName != "Shop" || now.Meta.SenderAddress != "shop@example.com" {
		t.Errorf("saved: %+v %+v", c, now.Meta)
	}
	s.Page(at, super, 200, []string{"Set. Type to replace it."}, []string{"hush"})
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("smtp.host", "", "smtp.password", "other", "meta.senderName", "Typed"), super), `id="smtp.host-error"`)
	if strings.Contains(page, "other") || !strings.Contains(page, `value="Typed"`) || s.App.Settings().SMTP.Password != "hush" {
		t.Errorf("a refused form:\n%s", page)
	}
}

func TestMailTest(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/mail/test"
	page := s.Page(at, super, 200, []string{`value="` + devusers.SuperuserEmail + `"`, `<option value="verification" selected>`, `<option value="_superusers">`}, []string{`<option value="demo1">`})
	if strings.Index(page, `value="users"`) > strings.Index(page, `value="_superusers"`) {
		t.Error("the system collection isn't last")
	}
	s.Page(at+"?collection=users&template=otp", super, 200, []string{`<option value="users" selected>`, `<option value="otp" selected>`}, nil)

	for _, template := range []string{"verification", "password-reset", "email-change", "otp", "login-alert"} {
		s.App.TestMailer.Reset()
		res := s.Do("POST", at, s.Form(at, super).With("template", template, "collection", "users", "email", "to@example.com"), super)
		if page := s.Body(res); res.StatusCode != 200 || !strings.Contains(page, "Sent to to@example.com.") {
			t.Errorf("%s: %d\n%s", template, res.StatusCode, page)
		}
		if m := s.App.TestMailer.LastMessage(); s.App.TestMailer.TotalSend() != 1 || m.To[0].Address != "to@example.com" {
			t.Errorf("%s: sent %+v", template, m)
		}
	}
	s.App.TestMailer.Reset()
	res := s.Do("POST", at, s.Form(at, super).With("template", "otp", "email", "<nope>"), super)
	if page := s.Body(res); res.StatusCode != 400 || !strings.Contains(page, `<p class="err">Failed to send the test email.`) || !strings.Contains(page, `value="&lt;nope&gt;"`) ||
		!strings.Contains(page, `id="email-error"`) || !strings.Contains(page, `<option value="otp" selected>`) || s.App.TestMailer.TotalSend() != 0 {
		t.Errorf("a bad address: %d\n%s", res.StatusCode, page)
	}
}

func TestStorage(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/storage/"
	refuse, uploads := false, 0
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		switch {
		case refuse:
			http.Error(w, "<Error><Code>AccessDenied</Code><Message>No.</Message></Error>", http.StatusForbidden)
		case r.Method == http.MethodPut:
			uploads++
		default:
			_, _ = io.WriteString(w, `<?xml version="1.0"?><ListBucketResult><IsTruncated>false</IsTruncated></ListBucketResult>`)
		}
	}))
	defer s3.Close()

	s.Page(at, super, 200, []string{"are kept on the app&#39;s disk", "from <strong>the app's disk</strong> to <strong>S3 storage</strong>"}, []string{"Test the connection"})
	if page := s.Refused(s.Do("POST", at, s.Form(at, super).With("s3.enabled", "on", "s3.bucket", "files", "s3.secret", "hush"), super), `id="s3.endpoint-error"`); strings.Contains(page, "hush") || !strings.Contains(page, `value="files"`) {
		t.Errorf("a refused form:\n%s", page)
	}
	s.Saved(s.Do("POST", at, s.Form(at, super).With("s3.enabled", "on", "s3.endpoint", s3.URL, "s3.bucket", "files", "s3.region", "here", "s3.accessKey", "key", "s3.secret", "hush", "s3.forcePathStyle", "on"), super))
	if c := s.App.Settings().S3; c != (core.S3Config{Enabled: true, Endpoint: s3.URL, Bucket: "files", Region: "here", AccessKey: "key", Secret: "hush", ForcePathStyle: true}) {
		t.Errorf("saved: %+v", c)
	}
	s.Page(at, super, 200, []string{"are kept in S3 storage", "to <strong>the app's disk</strong>", "Set. Type to replace it.", "Test the connection"}, []string{"hush"})

	test := func(want string, pairs ...string) {
		t.Helper()
		page := s.Body(s.Do("POST", at, s.Form(at, super).With(append(pairs, "action", "test")...), super))
		if !strings.Contains(page, want) || strings.Contains(page, "typed") {
			t.Errorf("a test: want %q in\n%s", want, page)
		}
	}
	test("Connected.")
	if uploads != 1 {
		t.Errorf("%d test files", uploads)
	}
	test("Save your changes first", "s3.secret", "typed")
	test(`value="elsewhere"`, "s3.bucket", "elsewhere")
	refuse = true
	test(`<p class="err">Failed to test the S3 filesystem.`)
	if uploads != 1 || s.App.Settings().S3.Bucket != "files" {
		t.Error("a test changed something")
	}
	s.Saved(s.Do("POST", at, s.Form(at, super).Set("s3.enabled").Values, super))
	if s.App.Settings().S3.Enabled {
		t.Error("still in S3")
	}
}
