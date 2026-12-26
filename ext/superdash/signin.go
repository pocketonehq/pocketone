package superdash

import (
	"cmp"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

// The addresses under LoginPath.
const (
	otpPath    = LoginPath + "/otp"
	codePath   = LoginPath + "/code"
	oauth2Path = LoginPath + "/oauth2"
	forgotPath = LoginPath + "/forgot"
	startOver  = LoginPath + "/new"
)

// PocketBase's own return address for OAuth2, which is the one registered with an app's providers.
const oauth2RedirectPath = "/api/oauth2-redirect"

// statePrefix marks the OAuth2 sign-ins started here. PocketBase's own have the id of a realtime client as the state.
const statePrefix = "superdash."

func (d *dash) routes(r *router.Router[*core.RequestEvent]) {
	r.GET(LoginPath, d.step)
	r.GET(LoginPath+"/{path...}", func(e *core.RequestEvent) error { // "Start over", and a reload of a page that answered a form
		setFlow(e, flow{})
		return e.Redirect(http.StatusSeeOther, LoginPath)
	})
	r.GET(otpPath, func(e *core.RequestEvent) error { return d.render(e, "otp", http.StatusOK, PageData{}) })
	r.GET(forgotPath, func(e *core.RequestEvent) error { return d.render(e, "forgot", http.StatusOK, PageData{}) })
	r.GET(oauth2Path+"/{collection}/{provider}", d.startOAuth2)
	r.GET(oauth2Path, d.finishOAuth2).Bind(apis.SkipSuccessActivityLog()) // the address has the provider's code
	for path, handler := range map[string]func(*core.RequestEvent) error{
		LoginPath: d.login, otpPath: d.sendOTP, codePath: d.useOTP, forgotPath: d.forgot, LogoutPath: d.logout,
		verificationPath: d.confirmVerification, passwordResetPath: d.confirmPasswordReset, emailChangePath: d.confirmEmailChange,
		setupPath: d.setup, ColorSchemePath: d.setColorScheme, SwitchPath: d.switchDashboard,
	} {
		r.POST(path, handler).BindFunc(sameOrigin)
	}
	r.POST(setupBackupPath, d.setupBackup).Bind(apis.BodyLimit(0)).BindFunc(sameOrigin)
	// after the route's own middlewares, which keep the code out of the logs
	r.Bind(&hook.Handler[*core.RequestEvent]{Id: "superdashOAuth2", Priority: 1, Func: oauth2Return})
}

const flowCookie = "pb_superdash_signin"

// flow is a sign-in under way. It's kept in an HttpOnly cookie, and nothing in it is trusted: PocketBase's endpoints
// check every id.
type flow struct {
	Next    string   `json:"next,omitempty"` // the page that was asked for
	MFA     string   `json:"mfa,omitempty"`  // the first of two steps is done
	Email   string   `json:"email,omitempty"`
	OTPs    []otp    `json:"otps,omitempty"` // sent to Email
	OAuth2  *attempt `json:"oauth2,omitempty"`
	Problem string   `json:"problem,omitempty"` // for the next page to say

	account *core.Record // whose first step is done
	method  string       // that step's
}

// otp is a one-time password PocketBase sent, or says it did when there's no such account.
type otp struct {
	Collection string `json:"c"`
	Id         string `json:"id"`
}

// attempt is an OAuth2 sign-in the browser was sent to a provider for.
type attempt struct {
	Collection  string `json:"c"`
	Provider    string `json:"p"`
	State       string `json:"s"`
	Verifier    string `json:"v"`
	RedirectURL string `json:"r"`
}

const tooLate = "That took too long. Sign in again."

// flow reads the sign-in under way.
func (d *dash) flow(e *core.RequestEvent) flow {
	f := flow{}
	if c, err := e.Request.Cookie(flowCookie); err == nil {
		if b, err := base64.RawURLEncoding.DecodeString(c.Value); err != nil || json.Unmarshal(b, &f) != nil {
			return flow{}
		}
	}
	return d.resolve(f)
}

// resolve finds whose first step is done, and starts over when that was too long ago.
func (d *dash) resolve(f flow) flow {
	if f.MFA == "" {
		return f
	}
	if mfa, err := d.app.FindMFAById(f.MFA); err == nil {
		rec, err := d.app.FindRecordById(mfa.CollectionRef(), mfa.RecordRef())
		if err == nil && !mfa.HasExpired(rec.Collection().MFA.DurationTime()) {
			f.account, f.method = rec, mfa.Method()
			return f
		}
	}
	return flow{Next: f.Next, Problem: tooLate}
}

func setFlow(e *core.RequestEvent, f flow) {
	b, _ := json.Marshal(f) // strings only
	if string(b) != "{}" {
		setCookie(e, flowCookie, base64.RawURLEncoding.EncodeToString(b), 3600)
	} else if _, err := e.Request.Cookie(flowCookie); err == nil {
		setCookie(e, flowCookie, "", -1)
	}
}

// pageAddress is next when it's the address of one of the dashboard's pages, else the home page.
func pageAddress(next string) string {
	u, err := url.Parse(next)
	if err != nil || u.IsAbs() || u.Host != "" || strings.ContainsAny(next, "\\\r\n\t") || strings.Contains(u.Path+"/", "/../") || !ours(u.Path) {
		return HomePath
	}
	return u.RequestURI()
}

// offers reports whether accounts of c can sign in with a method (as PocketBase's MFA names them).
func offers(c *core.Collection, method string) bool {
	switch method {
	case core.MFAMethodPassword:
		return c.PasswordAuth.Enabled
	case core.MFAMethodOTP:
		return c.OTP.Enabled
	}
	return c.OAuth2.Enabled && len(c.OAuth2.Providers) > 0
}

// collections are where an account may be that signs in with a method, in the order they are tried: superusers, then the
// allowed auth collections in the setting's order, else by name. After the first of two steps it's the account's own, and
// only with another method.
func (d *dash) collections(f flow, method string) ([]*core.Collection, error) {
	cols, err := d.app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		return nil, err
	}
	cols = slices.DeleteFunc(cols, func(c *core.Collection) bool {
		return !d.allows(c) || !offers(c, method) || (f.account != nil && (c.Id != f.account.Collection().Id || method == f.method))
	})
	last := func(c *core.Collection) int {
		if c.Name == core.CollectionNameSuperusers {
			return 0
		}
		return 1
	}
	slices.SortFunc(cols, func(a, b *core.Collection) int {
		return cmp.Or(cmp.Compare(last(a), last(b)), cmp.Compare(slices.Index(d.cfg.Collections, a.Name), slices.Index(d.cfg.Collections, b.Name)),
			strings.Compare(a.Name, b.Name))
	})
	return cols, nil
}

// ways fills in how someone can sign in now.
func (d *dash) ways(f flow, data *PageData) error {
	data.Second, data.Again = f.account != nil, startOver
	if f.Next != "" {
		data.Again = pageAddress(f.Next)
	}
	passwords, err := d.collections(f, core.MFAMethodPassword)
	if err != nil {
		return err
	}
	otps, err := d.collections(f, core.MFAMethodOTP)
	if err != nil {
		return err
	}
	oauth2, err := d.collections(f, core.MFAMethodOAuth2)
	if err != nil {
		return err
	}
	data.Password, data.OTP = len(passwords) > 0, len(otps) > 0
	seen := map[string]int{}
	for _, c := range oauth2 {
		for _, p := range c.OAuth2.Providers {
			seen[p.Name]++
		}
	}
	for _, c := range oauth2 {
		for _, p := range c.OAuth2.Providers {
			provider, err := p.InitProvider()
			if err != nil {
				continue // PocketBase leaves it out too
			}
			label := cmp.Or(provider.DisplayName(), p.Name)
			if seen[p.Name] > 1 {
				label += " (" + c.Name + ")"
			}
			data.Providers = append(data.Providers, Provider{
				Label: label, Path: oauth2Path + "/" + url.PathEscape(c.Id) + "/" + url.PathEscape(p.Name),
				Logo: template.URL("data:image/svg+xml," + url.PathEscape(provider.Logo())),
			})
		}
	}
	return nil
}

// signIn is the page for someone who opens one of the dashboard's pages signed out. It starts a new sign-in, which leads
// to that page.
func (d *dash) signIn(e *core.RequestEvent, status int) error {
	r, f := e.Request, d.flow(e)
	// not for what a page of a session that ended loads by itself
	if dest := r.Header.Get("Sec-Fetch-Dest"); r.Method == http.MethodGet && (dest == "" || dest == "document") && !d.site.Static(r.URL.Path) {
		f = flow{}
		if next := r.URL.RequestURI(); next != HomePath && len(next) < 2000 {
			f.Next = next
		}
		setFlow(e, f)
	}
	return d.signInPage(e, f, status, "", "")
}

func (d *dash) signInPage(e *core.RequestEvent, f flow, status int, identity, problem string) error {
	data := PageData{Identity: identity, Error: problem}
	if err := d.ways(f, &data); err != nil {
		return e.InternalServerError("", err)
	}
	if identity == "" && f.account != nil {
		data.Identity = f.account.Email()
	}
	return d.render(e, "signin", status, data)
}

func (d *dash) codePage(e *core.RequestEvent, f flow, status int, problem string) error {
	data := PageData{Email: f.Email, Error: problem}
	if err := d.ways(f, &data); err != nil {
		return e.InternalServerError("", err)
	}
	return d.render(e, "code", status, data)
}

// step is the sign-in page, or the next one of a sign-in that's between two steps.
func (d *dash) step(e *core.RequestEvent) error {
	f := d.flow(e)
	problem := f.Problem
	f.Problem = ""
	if f.account == nil && len(f.OTPs) == 0 && problem == "" {
		if d.signedIn(e) && !d.opensStock(e) {
			return e.Redirect(http.StatusSeeOther, HomePath)
		}
		f = flow{}
	}
	setFlow(e, f)
	if len(f.OTPs) > 0 {
		return d.codePage(e, f, http.StatusOK, problem)
	}
	return d.signInPage(e, f, http.StatusOK, "", problem)
}

func toStep(e *core.RequestEvent, f flow) error {
	setFlow(e, f)
	return e.Redirect(http.StatusSeeOther, LoginPath)
}

// accepted reports whether a method took what was typed: the account is signed in, or needs a second step.
func (a answer) accepted() bool { return a.status == http.StatusOK || a.MFAId != "" }

// proceed signs an accepted account in, or goes on to its second step.
func (d *dash) proceed(e *core.RequestEvent, f flow, res answer) error {
	if res.status == http.StatusOK {
		rec, err := d.app.FindAuthRecordByToken(res.Token, core.TokenTypeAuth)
		if err != nil {
			return e.InternalServerError("", fmt.Errorf("superdash: the auth endpoint's token isn't valid: %w", err))
		}
		if rec.IsSuperuser() && f.Next == "" { // signing in here for the dashboard itself, not one of its pages, chooses it
			if err := d.prefer(rec, Name); err != nil {
				return e.InternalServerError("", err)
			}
		}
		setSession(e, res.Token, int(rec.Collection().AuthToken.Duration))
		setFlow(e, flow{})
		return e.Redirect(http.StatusSeeOther, pageAddress(f.Next))
	}
	f = d.resolve(flow{Next: f.Next, MFA: res.MFAId})
	otps, err := d.collections(f, core.MFAMethodOTP)
	if err != nil {
		return e.InternalServerError("", err)
	}
	if f.account != nil && len(otps) > 0 && f.account.Email() != "" {
		if f, _, err = d.requestOTPs(e, f, otps, f.account.Email()); err != nil {
			return e.InternalServerError("", err)
		}
		if len(f.OTPs) == 0 {
			f.Problem = "The one-time password couldn't be sent. Try again in a few minutes."
		}
	}
	return toStep(e, f)
}

// login finds the account by trying the password in each collection until one takes it, so nobody has to know which
// collection they are in. Each try is PocketBase's own auth endpoint, so the collection's auth rule, MFA, rate limits,
// superuser IP allowlist and auth hooks apply as they do over REST.
func (d *dash) login(e *core.RequestEvent) error {
	identity, password := strings.TrimSpace(e.Request.PostFormValue("identity")), e.Request.PostFormValue("password")
	f := d.flow(e)
	if f.Problem != "" { // the first step is too long ago
		return toStep(e, f)
	}
	cols, err := d.collections(f, core.MFAMethodPassword)
	if err != nil {
		return e.InternalServerError("", err)
	}
	failed := answer{status: http.StatusBadRequest} // the answer to show: a wrong password only when no collection said more
	for _, c := range cols {
		res, err := d.api.auth(e, c, "auth-with-password", map[string]string{"identity": identity, "password": password, "mfaId": f.MFA})
		if err != nil {
			return e.InternalServerError("", err)
		}
		if res.accepted() {
			return d.proceed(e, f, res)
		}
		if failed.status == http.StatusBadRequest {
			failed = res
		}
	}
	status, msg := failed.problem("Wrong email or password.")
	return d.signInPage(e, f, status, identity, msg)
}

// problem is the page status and message for a sign-in that failed, with what to say when PocketBase only says that it's
// wrong.
func (a answer) problem(wrong string) (int, string) {
	switch a.status {
	case http.StatusBadRequest:
		return http.StatusUnauthorized, wrong
	case http.StatusForbidden:
		return http.StatusForbidden, "This account isn't allowed to sign in."
	case http.StatusTooManyRequests:
		return a.status, "Too many attempts. Wait a few minutes and try again."
	}
	return a.status, "Sign-in failed. Try again."
}

// mailed is what came of asking several collections to send an email. Whether one has the account is never said.
type mailed struct{ badEmail, tooMany bool }

func (m mailed) problem() (int, string) {
	if m.badEmail {
		return http.StatusBadRequest, "Enter an email address."
	}
	return http.StatusTooManyRequests, "Too many attempts. Wait a few minutes and try again."
}

// requestOTPs has a one-time password sent to email from every collection that has it. The earlier ones stay when no new
// ones could be sent.
func (d *dash) requestOTPs(e *core.RequestEvent, f flow, cols []*core.Collection, email string) (flow, mailed, error) {
	var sent []otp
	m := mailed{}
	for _, c := range cols {
		res, err := d.api.auth(e, c, "request-otp", map[string]string{"email": email})
		if err != nil {
			return f, m, err
		}
		if res.OTPId != "" {
			sent = append(sent, otp{c.Id, res.OTPId})
		}
		m.badEmail = m.badEmail || res.wrong("email") != ""
		m.tooMany = m.tooMany || res.status == http.StatusTooManyRequests
	}
	if len(sent) > 0 {
		f.OTPs, f.Email, m = sent, email, mailed{}
	}
	return f, m, nil
}

// sendOTP sends one-time passwords to the address that was typed, or in the second step to the account's own.
func (d *dash) sendOTP(e *core.RequestEvent) error {
	f, email := d.flow(e), strings.TrimSpace(e.Request.PostFormValue("email"))
	if f.Problem != "" {
		return toStep(e, f)
	}
	if f.account != nil {
		email = f.account.Email()
	}
	cols, err := d.collections(f, core.MFAMethodOTP)
	if err != nil {
		return e.InternalServerError("", err)
	}
	f, m, err := d.requestOTPs(e, f, cols, email)
	if err != nil {
		return e.InternalServerError("", err)
	}
	if m == (mailed{}) {
		return toStep(e, f)
	}
	status, msg := m.problem()
	if len(f.OTPs) > 0 {
		return d.codePage(e, f, status, msg)
	}
	return d.render(e, "otp", status, PageData{Identity: email, Error: msg})
}

// useOTP tries the typed one-time password in each collection that sent one.
func (d *dash) useOTP(e *core.RequestEvent) error {
	f, code := d.flow(e), strings.TrimSpace(e.Request.PostFormValue("code"))
	if len(f.OTPs) == 0 {
		return toStep(e, flow{Next: f.Next, Problem: tooLate})
	}
	cols, err := d.collections(f, core.MFAMethodOTP)
	if err != nil {
		return e.InternalServerError("", err)
	}
	failed := answer{status: http.StatusBadRequest}
	for _, o := range f.OTPs {
		i := slices.IndexFunc(cols, func(c *core.Collection) bool { return c.Id == o.Collection })
		if i < 0 {
			continue
		}
		res, err := d.api.auth(e, cols[i], "auth-with-otp", map[string]string{"otpId": o.Id, "password": code, "mfaId": f.MFA})
		if err != nil {
			return e.InternalServerError("", err)
		}
		if res.accepted() {
			return d.proceed(e, f, res)
		}
		// PocketBase counts tries only for accounts that exist, so "too many" isn't said apart from "wrong"
		if res.status != http.StatusTooManyRequests && failed.status == http.StatusBadRequest {
			failed = res
		}
	}
	status, msg := failed.problem("That one-time password is wrong or too old, or there were too many tries. Try again, or send another.")
	return d.codePage(e, f, status, msg)
}

// startOAuth2 sends the browser to a provider. The state and the PKCE verifier stay in the cookie.
func (d *dash) startOAuth2(e *core.RequestEvent) error {
	if from := e.Request.Header.Get("Sec-Fetch-Site"); from != "" && from != "same-origin" { // it's for the sign-in page's buttons
		return e.Redirect(http.StatusSeeOther, HomePath)
	}
	f, name := d.flow(e), e.Request.PathValue("provider")
	if f.Problem != "" {
		return toStep(e, f)
	}
	cols, err := d.collections(f, core.MFAMethodOAuth2)
	if err != nil {
		return e.InternalServerError("", err)
	}
	for _, c := range cols {
		if c.Id != e.Request.PathValue("collection") {
			continue
		}
		res, err := d.api.send(e, request{method: http.MethodGet, path: "/api/collections/" + url.PathEscape(c.Id) + "/auth-methods"})
		if err != nil {
			return e.InternalServerError("", err)
		}
		for _, p := range res.OAuth2.Providers {
			if p.Name != name {
				continue
			}
			f.OAuth2 = &attempt{Collection: c.Id, Provider: name, State: statePrefix + p.State, Verifier: p.CodeVerifier, RedirectURL: d.origin(e) + oauth2RedirectPath}
			setFlow(e, f)
			return e.Redirect(http.StatusSeeOther, strings.Replace(p.AuthURL, p.State, f.OAuth2.State, 1)+url.QueryEscape(f.OAuth2.RedirectURL))
		}
	}
	f.Problem = "That way to sign in isn't available now. Try again, or use another."
	return toStep(e, f)
}

// origin is the scheme and host the browser uses, where the cookies are. The app's own URL knows the scheme best.
func (d *dash) origin(e *core.RequestEvent) string {
	if u, err := url.Parse(d.app.Settings().Meta.AppURL); err == nil && u.Host == e.Request.Host {
		return u.Scheme + "://" + u.Host
	}
	if overTLS(e) {
		return "https://" + e.Request.Host
	}
	return "http://" + e.Request.Host
}

// oauth2Return takes the browser back from a provider for a sign-in that started here, so an app's providers need no
// other redirect URL than PocketBase's own. Apple posts its answer from its own site, and the cookies come only with the
// GET that follows.
func oauth2Return(e *core.RequestEvent) error {
	if e.Request.URL.Path != oauth2RedirectPath {
		return e.Next()
	}
	q := e.Request.URL.Query()
	data := apis.OAuth2RedirectData{State: q.Get("state"), Code: q.Get("code"), Error: q.Get("error")}
	if e.Request.Method == http.MethodPost {
		data = apis.OAuth2RedirectData{}
		if err := e.BindBody(&data); err != nil {
			return e.Next()
		}
	}
	if !strings.HasPrefix(data.State, statePrefix) {
		return e.Next()
	}
	return e.Redirect(http.StatusSeeOther, oauth2Path+"?"+url.Values{"state": {data.State}, "code": {data.Code}, "error": {data.Error}}.Encode())
}

// finishOAuth2 signs in with the code a provider gave. It always goes on to another page, so the code doesn't stay in the
// browser's history.
func (d *dash) finishOAuth2(e *core.RequestEvent) error {
	f, q := d.flow(e), e.Request.URL.Query()
	o := f.OAuth2
	if o == nil || subtle.ConstantTimeCompare([]byte(o.State), []byte(q.Get("state"))) != 1 {
		f.Problem = cmp.Or(f.Problem, "That sign-in took too long, or was started in another browser. Try again.")
		return toStep(e, f)
	}
	f.OAuth2 = nil
	cols, err := d.collections(f, core.MFAMethodOAuth2)
	if err != nil {
		return e.InternalServerError("", err)
	}
	i := slices.IndexFunc(cols, func(c *core.Collection) bool { return c.Id == o.Collection })
	if i < 0 || q.Get("code") == "" {
		f.Problem = "The sign-in was cancelled. Try again, or use another way."
		return toStep(e, f)
	}
	res, err := d.api.auth(e, cols[i], "auth-with-oauth2", map[string]string{
		"provider": o.Provider, "code": q.Get("code"), "codeVerifier": o.Verifier, "redirectURL": o.RedirectURL, "mfaId": f.MFA,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if res.accepted() {
		return d.proceed(e, f, res)
	}
	_, f.Problem = res.problem("That account couldn't sign in here. Try again, or use another way.")
	return toStep(e, f)
}

// forgot has a password reset email sent from every collection that has the address. The page says the same whether or
// not one does.
func (d *dash) forgot(e *core.RequestEvent) error {
	email := strings.TrimSpace(e.Request.PostFormValue("email"))
	cols, err := d.collections(flow{}, core.MFAMethodPassword)
	if err != nil {
		return e.InternalServerError("", err)
	}
	m := mailed{}
	for _, c := range cols {
		res, err := d.api.auth(e, c, "request-password-reset", map[string]string{"email": email})
		if err != nil {
			return e.InternalServerError("", err)
		}
		m.badEmail = m.badEmail || res.wrong("email") != ""
		m.tooMany = m.tooMany || res.status == http.StatusTooManyRequests
	}
	if m != (mailed{}) {
		status, msg := m.problem()
		return d.render(e, "forgot", status, PageData{Identity: email, Error: msg})
	}
	return d.render(e, "forgot", http.StatusOK, PageData{Notice: "If " + email + " has an account here, a link to set a new password is on its way to it."})
}
