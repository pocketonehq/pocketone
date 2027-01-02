package sessions

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	apitokensv1 "pocketone.dev/ext/contracts/api-tokens/v1"
	"pocketone.dev/ext/extkit"
)

// Only the authentication middleware puts an identity in the request context.
// The provider itself is the key, so the identity cannot travel between apps.
type identity struct {
	sid, collection, record string
	expires                 int64
}

func (s *service) current(ctx context.Context) (identity, bool) {
	i, ok := ctx.Value(s).(identity)
	return i, ok
}

func (s *service) authenticate(e *core.RequestEvent) error {
	if apitokensv1.FromRequest(e) != nil {
		return e.Next()
	}
	token := e.Request.Header.Get("Authorization")
	if len(token) > 7 && strings.EqualFold(token[:7], "Bearer ") {
		token = token[7:]
	}
	i, err := verify(e.Auth, token)
	if err == nil {
		err = i.live(e.App)
	}
	if err != nil {
		if errors.Is(err, errEnded) {
			return e.UnauthorizedError("Session ended.", nil)
		}
		return e.InternalServerError("Could not check session.", err)
	}
	e.Request = e.Request.WithContext(context.WithValue(e.Request.Context(), s, i))
	return e.Next()
}

var errEnded = errors.New("session ended")

func verify(r *core.Record, token string) (identity, error) {
	claims, err := security.ParseJWT(token, r.TokenKey()+r.Collection().AuthToken.Secret)
	if err != nil || claims[core.TokenClaimType] != core.TokenTypeAuth || claims[core.TokenClaimId] != r.Id || claims[core.TokenClaimCollectionId] != r.Collection().Id {
		return identity{}, errEnded
	}
	sid, _ := claims["sid"].(string)
	exp, _ := claims["exp"].(float64)
	if len(sid) != 32 || exp == 0 {
		return identity{}, errEnded
	}
	return identity{sid, r.Collection().Id, r.Id, int64(exp)}, nil
}

func (s *service) issue(e *core.RecordAuthRequestEvent) error {
	if extkit.InTx(e.App) {
		return e.InternalServerError("Cannot issue a session inside a transaction.", nil)
	}
	i := identity{collection: e.Record.Collection().Id, record: e.Record.Id}
	key := e.Record.TokenKey() + e.Collection.AuthToken.Secret
	platform, err := s.prepareToken(e, &i, key)
	if err != nil {
		return err
	}
	token := e.Token

	// PocketBase checks MFA inside the continuation. Don't evict another login
	// or publish its replacement until that continuation and the write succeed.
	out := e.Response
	stage := &authResponse{header: out.Header().Clone()}
	e.Response = &router.ResponseWriter{ResponseWriter: stage}
	defer func() { e.Response = out }()
	err = e.Next()
	if errors.Is(err, apis.ErrMFA) && stage.status == http.StatusUnauthorized {
		if writeErr := stage.publish(out); writeErr != nil {
			return writeErr
		}
		return err
	}
	if err != nil {
		return err
	}
	var body struct{ Token string }
	if stage.overflow || stage.status < 200 || stage.status >= 300 || json.Unmarshal(stage.body.Bytes(), &body) != nil || body.Token != token {
		return e.InternalServerError("Incomplete authentication response.", nil)
	}
	if err := s.commit(i, platform, key); err != nil {
		if errors.Is(err, errEnded) || errors.Is(err, sql.ErrNoRows) {
			return e.UnauthorizedError("Session ended.", nil)
		}
		return e.InternalServerError("Could not save session.", err)
	}
	return stage.publish(out)
}

func (s *service) prepareToken(e *core.RecordAuthRequestEvent, i *identity, key string) (string, error) {
	platform := ""
	if e.Get("sessions.refresh") == true {
		prev, ok := s.current(e.Request.Context())
		if !ok || prev.collection != i.collection || prev.record != i.record {
			return "", e.UnauthorizedError("Session required.", nil)
		}
		i.sid = prev.sid
	} else {
		switch e.AuthMethod {
		case core.MFAMethodPassword, core.MFAMethodOTP, core.MFAMethodOAuth2:
		default:
			return "", e.ForbiddenError("Unsupported login method.", nil)
		}
		values := e.Request.Header.Values("X-Session-Platform")
		platform = "web"
		if len(values) > 0 {
			platform = values[0]
		}
		if len(values) > 1 || (platform != "web" && platform != "desktop" && platform != "mobile") {
			return "", e.BadRequestError("Choose one platform: web, desktop or mobile.", nil)
		}
		i.sid = security.RandomStringWithAlphabet(32, "abcdefghijklmnopqrstuvwxyz0123456789")
	}
	claims, err := security.ParseJWT(e.Token, key)
	if err != nil {
		return "", err
	}
	exp, ok := claims["exp"].(float64)
	if !ok {
		return "", errEnded
	}
	i.expires = int64(exp)
	claims["sid"] = i.sid
	// NewJWT keeps the exp already present in the native claims.
	token, err := security.NewJWT(claims, key, 0)
	if err != nil {
		return "", err
	}
	e.Token = token
	return platform, nil
}

const maxAuthBody = 4 << 20

type authResponse struct {
	header   http.Header
	status   int
	body     bytes.Buffer
	overflow bool
}

func (r *authResponse) Header() http.Header    { return r.header }
func (r *authResponse) WriteHeader(status int) { r.status = status }

func (r *authResponse) Write(b []byte) (int, error) {
	if len(b) > maxAuthBody-r.body.Len() {
		r.overflow = true
		return 0, errors.New("session auth response exceeds 4 MiB")
	}
	return r.body.Write(b)
}

func (r *authResponse) publish(out http.ResponseWriter) error {
	clear(out.Header())
	for k, v := range r.header {
		out.Header()[k] = v
	}
	out.WriteHeader(r.status)
	_, err := r.body.WriteTo(out)
	return err
}
