package remoteclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// PasswordTokenTTL is how long a password login lasts: the session is swapped for a token of this length (PocketBase's
// impersonate, which a superuser may do for itself), so it lasts like a browser login. Changing the superuser's
// password ends it.
const PasswordTokenTTL = 30 * 24 * time.Hour

// mfaTries is how many codes a sign-in asks for (PocketBase itself refuses a superuser's sixth in three minutes).
const mfaTries = 3

// mfaTokenHelp is the way in when a one-time code can't finish the sign-in.
const mfaTokenHelp = "Generate a token in the dashboard (_superusers → the superuser → Impersonate) and pass it with --token-stdin"

// errMFA is a superuser with multi-factor authentication on and nowhere to ask for the code.
var errMFA = errors.New("this superuser has multi-factor authentication on. " + mfaTokenHelp)

// PasswordLogin signs in as one of the remote's superusers with email and password, through PocketBase's own auth
// API. It's for a remote with no browser sign-in (stock PocketBase, such as an instance a multisite host runs in
// Docker, or an app with oauth-server off): a multisite host checks the superuser's token with the instance. The
// session token is swapped for one of [PasswordTokenTTL] when the remote allows it. It asks nothing, so a superuser
// with multi-factor authentication on is refused; [Login] asks for the one-time code.
func PasswordLogin(ctx context.Context, c *Client, email, password string) (*LoginResult, error) {
	return passwordLogin(ctx, c, email, password, nil)
}

// superuserAuth is PocketBase's answer to a finished sign-in.
type superuserAuth struct {
	Token  string `json:"token"`
	Record struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"record"`
}

// passwordLogin is [PasswordLogin], with askCode to ask the person for the one-time code of a superuser with
// multi-factor authentication on (nil: there's nowhere to ask). askCode gets a line to show before the prompt.
func passwordLogin(ctx context.Context, c *Client, email, password string, askCode func(note string) (string, error)) (*LoginResult, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return nil, errors.New("enter the email and password of one of the app's superusers")
	}
	anon := *c
	anon.Token = ""
	var auth superuserAuth
	err := anon.JSON(ctx, http.MethodPost, "/api/collections/_superusers/auth-with-password",
		map[string]string{"identity": email, "password": password}, &auth)
	var ae *APIError
	if errors.As(err, &ae) && ae.Status == http.StatusUnauthorized {
		if mfaID, _ := ae.Body["mfaId"].(string); mfaID != "" {
			if askCode == nil {
				return nil, errMFA
			}
			auth, err = codeLogin(ctx, &anon, email, mfaID, askCode)
			if err != nil {
				return nil, err
			}
		}
	}
	switch {
	case errors.As(err, &ae) && (ae.Status == http.StatusBadRequest || ae.Status == http.StatusUnauthorized):
		return nil, fmt.Errorf("%s didn't accept that superuser email and password", c.Remote.URL)
	case err != nil:
		return nil, err
	case auth.Token == "":
		return nil, errors.New("the sign-in returned no token")
	}

	token := auth.Token
	signed := anon
	signed.Token = auth.Token
	var imp struct {
		Token string `json:"token"`
	}
	if err := signed.JSON(ctx, http.MethodPost, "/api/collections/_superusers/impersonate/"+auth.Record.ID,
		map[string]int{"duration": int(PasswordTokenTTL / time.Second)}, &imp); err == nil && imp.Token != "" {
		token = imp.Token
	}
	now := time.Now().UTC()
	cred := &Credential{Token: token, Via: "password", Email: auth.Record.Email, Collection: "_superusers", Created: now,
		Expires: jwtExpiry(token)}
	if cred.Email == "" {
		cred.Email = email
	}

	// the host must take the instance's superusers on its own routes (deploy, remote): ask it, when it says who you are
	probe := *c
	probe.Token = token
	w, err := probe.Whoami(ctx)
	switch {
	case errors.Is(err, ErrNoWhoami):
	case err != nil:
		return nil, err
	case w.Auth == nil:
		return nil, fmt.Errorf("%s accepted the password, but its host doesn't take the app's superusers for deploys yet: sign in with a token from the host (--token)", c.Remote.URL)
	}
	return &LoginResult{Credential: cred}, nil
}

// codeLogin finishes a sign-in that needs a second factor: it asks the remote to email a one-time code, asks the
// person for it, and signs in with the code and the password's mfaId.
//
// PocketBase answers a code request the same way whether or not it sent anything (it mails in the background, and
// makes up an id for an email it doesn't know), and refuses wrong, expired and never-sent codes alike, so the messages
// here don't say which it was.
func codeLogin(ctx context.Context, anon *Client, email, mfaID string, askCode func(note string) (string, error)) (superuserAuth, error) {
	var (
		auth superuserAuth
		otp  struct {
			ID string `json:"otpId"`
		}
		ae *APIError
	)
	err := anon.JSON(ctx, http.MethodPost, "/api/collections/_superusers/request-otp", map[string]string{"email": email}, &otp)
	switch {
	case errors.As(err, &ae) && ae.Status != 0:
		// one-time codes are off for superusers, or the sign-in name isn't an email
		return auth, fmt.Errorf("this superuser has multi-factor authentication on, and %s refused to email a one-time code: %s. %s",
			anon.Remote.URL, strings.TrimRight(ae.Message, "."), mfaTokenHelp)
	case err != nil:
		return auth, err
	case otp.ID == "":
		return auth, errors.New("the request for a one-time code returned no id")
	}

	note := fmt.Sprintf("This superuser has multi-factor authentication on. Asked %s to email a one-time code to %s.",
		anon.Remote.URL, email)
	for try := 1; ; try++ {
		code, err := askCode(note)
		if err != nil {
			return auth, err
		}
		if code = strings.TrimSpace(code); code == "" {
			return auth, errors.New("no code entered. If no email arrives, use a token instead. " + mfaTokenHelp)
		}
		err = anon.JSON(ctx, http.MethodPost, "/api/collections/_superusers/auth-with-otp",
			map[string]string{"otpId": otp.ID, "password": code, "mfaId": mfaID}, &auth)
		switch {
		case err == nil:
			return auth, nil
		case !errors.As(err, &ae) || ae.Status == 0:
			return auth, err
		case ae.Status != http.StatusBadRequest || !strings.Contains(ae.Message, "OTP"):
			// the password step expired, or too many codes were tried
			return auth, fmt.Errorf("the sign-in with the one-time code failed: %s. Run the command again to start over", strings.TrimRight(ae.Message, "."))
		case try == mfaTries:
			return auth, errors.New("that code is wrong or expired. Run the command again for a new one, or use a token instead. " + mfaTokenHelp)
		}
		note = "That code is wrong or expired."
	}
}

// jwtExpiry reads a JWT's exp claim (zero when it has none or isn't a JWT).
func jwtExpiry(token string) time.Time {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(b, &claims) != nil || claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(claims.Exp, 0).UTC()
}
