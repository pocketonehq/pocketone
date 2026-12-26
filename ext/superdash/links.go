package superdash

import (
	"cmp"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"pocketone.dev/ext/extkit"
)

// Where superdash.js posts the token of a link that PocketBase made for its own dashboard: /_/#/auth/confirm-...,
// in emails to every auth collection's accounts, and /_/#/pbinstall/... for the first superuser. What's after # doesn't
// reach the server, and as a form's content the token stays out of logs, the Referer header and the browser's history.
const (
	verificationPath  = LoginPath + "/confirm-verification"
	passwordResetPath = LoginPath + "/confirm-password-reset"
	emailChangePath   = LoginPath + "/confirm-email-change"
	setupPath         = LoginPath + "/pbinstall"
	setupBackupPath   = setupPath + "/backup"
)

// signsInHere reports whether accounts of c are known to use the dashboard. An app's own users mostly don't, so the
// pages of their links don't send them there.
func (d *dash) signsInHere(c *core.Collection) bool {
	return c.Name == core.CollectionNameSuperusers || slices.Contains(d.cfg.Collections, c.Name)
}

const badLink = "This link has expired or was already used."

// linkProblem is for an answer that isn't about what was typed.
func linkProblem(res answer) (int, string) {
	if res.status == http.StatusTooManyRequests {
		return res.status, "Too many attempts. Wait a few minutes and try again."
	}
	return http.StatusBadRequest, "That didn't work. Try again."
}

func (d *dash) confirmVerification(e *core.RequestEvent) error {
	token := e.Request.PostFormValue("token")
	claims, _ := security.ParseUnverifiedJWT(token)
	id, _ := claims[core.TokenClaimCollectionId].(string)
	email, _ := claims[core.TokenClaimEmail].(string)
	c, err := d.app.FindCachedCollectionByNameOrId(id)
	if err != nil || email == "" {
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: badLink})
	}
	if e.Request.PostFormValue("resend") != "" {
		res, err := d.api.auth(e, c, "request-verification", map[string]string{"email": email})
		if err != nil {
			return e.InternalServerError("", err)
		}
		if !res.ok() {
			status, msg := linkProblem(res)
			return d.render(e, "message", status, PageData{Error: msg, Token: token, Resend: true})
		}
		return d.render(e, "message", http.StatusOK, PageData{Notice: "If your address isn't confirmed yet, a new link is on its way to it."})
	}
	res, err := d.api.auth(e, c, "confirm-verification", map[string]string{"token": token})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if res.ok() {
		return d.render(e, "message", http.StatusOK, PageData{Notice: email + " is confirmed.", SignIn: d.signsInHere(c)})
	}
	status, msg := linkProblem(res)
	if res.wrong("token") != "" {
		msg = badLink
	}
	return d.render(e, "message", status, PageData{Error: msg, Token: token, Resend: true})
}

func (d *dash) confirmPasswordReset(e *core.RequestEvent) error {
	token := e.Request.PostFormValue("token")
	rec, err := d.app.FindAuthRecordByToken(token, core.TokenTypePasswordReset)
	if err != nil {
		claims, _ := security.ParseUnverifiedJWT(token)
		id, _ := claims[core.TokenClaimCollectionId].(string)
		c, err := d.app.FindCachedCollectionByNameOrId(id)
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: badLink, Forgot: err == nil && d.signsInHere(c)})
	}
	data := PageData{Token: token, Email: rec.Email()}
	if !e.Request.PostForm.Has("password") {
		return d.render(e, "reset-password", http.StatusOK, data)
	}
	res, err := d.api.auth(e, rec.Collection(), "confirm-password-reset", map[string]string{
		"token": token, "password": e.Request.PostFormValue("password"), "passwordConfirm": e.Request.PostFormValue("passwordConfirm"),
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if res.ok() {
		return d.render(e, "message", http.StatusOK, PageData{Notice: "Your password is changed. You can sign in with the new one.", SignIn: d.signsInHere(rec.Collection())})
	}
	status, msg := linkProblem(res)
	data.Error, data.Errors = refused(res, msg, "password", "passwordConfirm")
	return d.render(e, "reset-password", status, data)
}

func (d *dash) confirmEmailChange(e *core.RequestEvent) error {
	token := e.Request.PostFormValue("token")
	rec, err := d.app.FindAuthRecordByToken(token, core.TokenTypeEmailChange)
	if err != nil {
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: badLink})
	}
	claims, _ := security.ParseUnverifiedJWT(token)
	email, _ := claims[core.TokenClaimNewEmail].(string)
	data := PageData{Token: token, Email: email}
	if !e.Request.PostForm.Has("password") {
		return d.render(e, "change-email", http.StatusOK, data)
	}
	res, err := d.api.auth(e, rec.Collection(), "confirm-email-change", map[string]string{"token": token, "password": e.Request.PostFormValue("password")})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if res.ok() {
		return d.render(e, "message", http.StatusOK, PageData{Notice: "Your email address is changed. You can sign in with " + email + ".", SignIn: d.signsInHere(rec.Collection())})
	}
	if res.wrong("token") != "" { // the link is good, so it's the address
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: "Your email address can't be changed to " + email + "."})
	}
	status, msg := linkProblem(res)
	data.Error, data.Errors = refused(res, msg, "password")
	if data.Errors["password"] != "" {
		data.Errors["password"] = "Wrong password."
	}
	return d.render(e, "change-email", status, data)
}

// refused is what an endpoint said about each input, and what to say at the top: msg when it's about none of them.
func refused(res answer, msg string, inputs ...string) (string, map[string]string) {
	errs := map[string]string{}
	for _, name := range inputs {
		if wrong := res.wrong(name); wrong != "" {
			errs[name] = wrong
		}
	}
	if len(errs) > 0 {
		msg = "Nothing was changed. See below."
	}
	return msg, errs
}

const badSetup = "This setup link has expired, or the app already has a superuser. While it has none, restarting the app makes a new link."

// setup makes the first superuser, as whom the link's token signs in.
func (d *dash) setup(e *core.RequestEvent) error {
	token := e.Request.PostFormValue("token")
	if !d.canSetUp(token) {
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: badSetup, SignIn: true})
	}
	data := PageData{Token: token, Identity: strings.TrimSpace(e.Request.PostFormValue("email"))}
	if !e.Request.PostForm.Has("email") {
		return d.render(e, "setup", http.StatusOK, data)
	}
	password := e.Request.PostFormValue("password")
	res, err := d.api.post(e, token, "/api/collections/"+core.CollectionNameSuperusers+"/records", map[string]string{
		"email": data.Identity, "password": password, "passwordConfirm": e.Request.PostFormValue("passwordConfirm"),
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if !res.ok() {
		status, msg := linkProblem(res)
		data.Error, data.Errors = refused(res, cmp.Or(res.Message, msg), "email", "password", "passwordConfirm")
		return d.render(e, "setup", status, data)
	}
	c, err := d.app.FindCachedCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		return e.InternalServerError("", err)
	}
	res, err = d.api.auth(e, c, "auth-with-password", map[string]string{"identity": data.Identity, "password": password})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if !res.accepted() {
		return toStep(e, flow{Problem: "The superuser is created. Sign in."})
	}
	return d.proceed(e, flow{}, res)
}

func (d *dash) canSetUp(token string) bool {
	rec, err := d.app.FindAuthRecordByToken(token, core.TokenTypeAuth)
	return err == nil && rec.IsSuperuser()
}

// setupBackup starts the app from a backup. The file can be larger than memory, so it goes on to PocketBase as it comes
// in, once the token before it in the form is checked.
func (d *dash) setupBackup(e *core.RequestEvent) error {
	form, err := e.Request.MultipartReader()
	if err != nil {
		return e.BadRequestError("", err)
	}
	first, err := form.NextPart()
	if err != nil {
		return e.BadRequestError("", err)
	}
	b, err := io.ReadAll(io.LimitReader(first, 4096))
	if err != nil {
		return e.BadRequestError("", err)
	}
	token := string(b)
	if first.FormName() != "token" || !d.canSetUp(token) {
		return d.render(e, "message", http.StatusBadRequest, PageData{Error: badSetup, SignIn: true})
	}
	again := func(res answer) error {
		status, msg := linkProblem(res)
		return d.render(e, "setup", status, PageData{Token: token, Error: cmp.Or(res.wrong("file"), res.Message, msg)})
	}
	file, err := form.NextPart()
	if err != nil || file.FormName() != "file" || file.FileName() == "" {
		return again(answer{Message: "Choose a backup, a .zip file."})
	}

	name := file.FileName()
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	copied := make(chan struct{})
	go func() {
		defer extkit.Recover(e.App, "superdash: a backup's upload")
		defer close(copied)
		defer pw.CloseWithError(io.ErrUnexpectedEOF) // after a panic the reader gets this; otherwise the pipe is closed already
		part, err := w.CreateFormFile("file", name)
		if err == nil {
			_, err = io.Copy(part, file)
		}
		pw.CloseWithError(cmp.Or(err, w.Close()))
	}()
	res, err := d.api.send(e, request{method: http.MethodPost, path: "/api/backups/upload", token: token, contentType: w.FormDataContentType(), body: pr})
	pr.Close() // ends the copy when PocketBase refused before the end
	<-copied   // it reads this request's body
	if err != nil {
		return e.InternalServerError("", err)
	}
	if !res.ok() {
		return again(res)
	}
	res, err = d.api.send(e, request{method: http.MethodPost, path: "/api/backups/" + url.PathEscape(name) + "/restore", token: token})
	if err != nil {
		return e.InternalServerError("", err)
	}
	if !res.ok() {
		return again(res)
	}
	return d.render(e, "message", http.StatusOK, PageData{
		Notice: "Restoring " + name + ". The app restarts when it's done. Wait a few seconds, then sign in with an account from the backup.", SignIn: true,
	})
}
