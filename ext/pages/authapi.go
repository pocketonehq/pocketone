package pages

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// ctx.session's sign-in methods go through PocketBase's own auth endpoints (auth-with-password, auth-with-otp,
// auth-with-oauth2), in-process through the same router ctx.pb() uses, so every PocketBase check applies as it does
// for a browser calling the API: MFA, the auth rate limits, auth alerts and the OnRecordAuth*Request hooks. Pages only
// keeps the token PocketBase gives back in the pb_auth cookie.
//
// MFA works as in PocketBase: when an account needs a second factor, the first sign-in fails with a 401 whose
// response carries an mfaId, and the second sign-in (with another method) passes that mfaId. Pages remembers the
// pending mfaId in the pb_mfa cookie, so the second call doesn't have to carry it; an mfaId in the options wins.

const mfaCookie = "pb_mfa"

// mfaMessage is the error a first sign-in step gives when the account needs a second one.
const mfaMessage = "This account needs a second sign-in step (MFA). Sign in again with another method to finish."

// authError is a failed sign-in as PocketBase answered it. The driver copies status and response onto the thrown
// Error, the way the JS SDK's ClientResponseError carries them (e.response.mfaId for MFA).
type authError struct {
	PagesAuth bool // marks it for the driver
	Status    int
	Response  map[string]any
	Msg       string
}

func (e *authError) Error() string { return e.Msg }

type pendingMFA struct {
	MfaId      string `json:"mfaId"`
	Collection string `json:"collection"`
}

// pendingMFA returns the mfaId of a sign-in in col that waits for its second step, or "". A cookie whose MFA session
// is gone (expired, or already used) is dropped.
func (r *request) pendingMFA(col *core.Collection) string {
	raw := r.cookies()[mfaCookie]
	if raw == "" {
		return ""
	}
	var p pendingMFA
	if json.Unmarshal([]byte(raw), &p) != nil || p.MfaId == "" {
		r.clearPendingMFA()
		return ""
	}
	if p.Collection != col.Name {
		return ""
	}
	mfa, err := r.p.app.FindMFAById(p.MfaId)
	if err != nil || mfa.CollectionRef() != col.Id || mfa.HasExpired(col.MFA.DurationTime()) {
		r.clearPendingMFA()
		return ""
	}
	return p.MfaId
}

func (r *request) clearPendingMFA() {
	if _, ok := r.cookies()[mfaCookie]; ok {
		r.setCookie(mfaCookie, "", r.oauth2CookieOpts(0))
	}
}

// mfaSessionErrors are the 400 messages PocketBase's checkMFA gives for an mfaId it won't take.
var mfaSessionErrors = map[string]bool{
	"Invalid or expired MFA session.":                true,
	"Invalid MFA session.":                           true,
	"A different authentication method is required.": true,
}

// authVia signs in through PocketBase's /api/collections/{col}/{action} endpoint and, on success, sets the session
// cookie with the token PocketBase made. It returns { token, record, meta? }. canRetry: the call can be repeated
// (a password sign-in; an OTP or OAuth2 code works once), so a stale pending mfaId is dropped and the call made
// again as a first step instead of failing.
func (r *request) authVia(col *core.Collection, action string, body, opts, headers map[string]any, canRetry bool) (map[string]any, error) {
	mfaId, _ := opts["mfaId"].(string)
	fromCookie := false
	if mfaId == "" {
		mfaId = r.pendingMFA(col)
		fromCookie = mfaId != ""
	}
	if headers == nil {
		headers = map[string]any{}
	}
	headers["Content-Type"] = "application/json"
	send := func(mfaId string) (int, map[string]any, error) {
		if mfaId != "" {
			body["mfaId"] = mfaId
		} else {
			delete(body, "mfaId")
		}
		res, err := r.apiSend(map[string]any{
			"url":     sdkBaseURL + "/api/collections/" + url.PathEscape(col.Name) + "/" + action,
			"method":  http.MethodPost,
			"body":    body,
			"headers": headers,
		})
		if err != nil {
			return 0, nil, err
		}
		status, _ := res["statusCode"].(int)
		parsed, _ := res["json"].(map[string]any)
		if parsed == nil {
			parsed = map[string]any{}
		}
		return status, parsed, nil
	}

	status, parsed, err := send(mfaId)
	if err != nil {
		return nil, err
	}
	if fromCookie && status == http.StatusBadRequest {
		if msg, _ := parsed["message"].(string); mfaSessionErrors[msg] {
			// the remembered second step belongs to another sign-in (another account, or the same method again)
			r.clearPendingMFA()
			if canRetry {
				if status, parsed, err = send(""); err != nil {
					return nil, err
				}
			}
		}
	}
	if status != http.StatusOK {
		return nil, r.authFailed(col, status, parsed)
	}

	token, _ := parsed["token"].(string)
	rec, err := r.p.app.FindAuthRecordByToken(token, core.TokenTypeAuth)
	if err != nil {
		return nil, &authError{PagesAuth: true, Status: http.StatusBadRequest, Response: parsed, Msg: "Failed to authenticate."}
	}
	r.clearPendingMFA()
	r.setSession(token, rec)
	out := map[string]any{"token": token, "record": rec}
	if meta, ok := parsed["meta"]; ok {
		out["meta"] = meta
	}
	return out, nil
}

// authFailed turns PocketBase's error answer into an authError. A 401 with an mfaId is MFA's first step: the mfaId
// is remembered for the second.
func (r *request) authFailed(col *core.Collection, status int, parsed map[string]any) error {
	msg, _ := parsed["message"].(string)
	if id, _ := parsed["mfaId"].(string); id != "" {
		val, _ := json.Marshal(pendingMFA{MfaId: id, Collection: col.Name})
		ttl := col.MFA.DurationTime()
		if ttl <= 0 {
			ttl = oauth2StateTTL
		}
		r.setCookie(mfaCookie, string(val), r.oauth2CookieOpts(int(ttl/time.Second)))
		msg = mfaMessage
	}
	if msg == "" {
		msg = "Failed to authenticate."
	}
	return &authError{PagesAuth: true, Status: status, Response: parsed, Msg: msg}
}
