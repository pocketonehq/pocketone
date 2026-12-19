package apitokens

import (
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// seedCode stores a codes row for the CLI client and the test superuser, as /authorize or /device would.
func seedCode(t *testing.T, e *env, kind, secret string, set map[string]any) {
	t.Helper()
	codes, err := e.app.FindCollectionByNameOrId(CodesCollectionId)
	if err != nil {
		t.Fatal(err)
	}
	su, err := e.app.FindAuthRecordByEmail(core.CollectionNameSuperusers, "test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	r := core.NewRecord(codes)
	r.Set("kind", kind)
	r.Set("hash", oauthHashSecret(secret))
	r.Set("client_id", CLIClientId)
	r.Set("scopes", []string{"deploy"})
	r.Set("owner_collection", su.Collection().Id)
	r.Set("owner", su.Id)
	r.Set("expires", time.Now().Add(time.Minute).UTC())
	for k, v := range set {
		r.Set(k, v)
	}
	if err := e.app.Save(r); err != nil {
		t.Fatal(err)
	}
}

const testRedirect = "http://127.0.0.1:43123/callback"

// pair exchanges a fresh authorization code for an access and refresh token.
func pair(t *testing.T, e *env, code string) (access, refresh string) {
	t.Helper()
	verifier, challenge := pkce()
	seedCode(t, e, KindCode, code, map[string]any{"redirect_uri": testRedirect, "challenge": challenge})
	st, out := postToken(t, e.url, url.Values{"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {testRedirect}, "client_id": {CLIClientId}, "code_verifier": {verifier}})
	if st != 200 {
		t.Fatalf("token: %d %v", st, out)
	}
	return out["access_token"].(string), out["refresh_token"].(string)
}

func refresh(t *testing.T, e *env, rt string) (int, map[string]any) {
	t.Helper()
	return postToken(t, e.url, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {rt}, "client_id": {CLIClientId}})
}

// Revoking an OAuth access token any way but /revoke also ends its refresh token, so the client can't refresh its
// way back in. A token deleted because it expired keeps its refresh token: refreshing after expiry is the point.
func TestRevokeEndsRefresh(t *testing.T) {
	e := newEnv(t, OAuthConfig{})
	tokenId := func(access string) string {
		t.Helper()
		info, err := e.tk.Verify(access)
		if err != nil {
			t.Fatal(err)
		}
		return info.Token.Id
	}
	revokes := map[string]func(access string) error{
		"Revoke": func(access string) error { return e.tk.Revoke(tokenId(access)) },
		"RevokeAll": func(access string) error {
			info, _ := e.tk.Verify(access)
			owner, err := e.app.FindRecordById(info.Token.GetString("owner_collection"), info.Token.GetString("owner"))
			if err != nil {
				return err
			}
			_, err = e.tk.RevokeAll(owner)
			return err
		},
		"record delete": func(access string) error { // the dashboard's records API and the superuser UI
			rec, err := e.tk.Get(tokenId(access))
			if err != nil {
				return err
			}
			return e.app.Delete(rec)
		},
	}
	for name, revoke := range revokes {
		access, rt := pair(t, e, "code-"+name)
		if err := revoke(access); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if st, out := refresh(t, e, rt); st != 400 || out["error"] != "invalid_grant" {
			t.Fatalf("%s: refresh after revoke: %d %v", name, st, out)
		}
	}

	// /revoke, with either token, ends both
	for _, which := range []string{"access", "refresh"} {
		access, rt := pair(t, e, "code-revoke-"+which)
		tok := map[string]string{"access": access, "refresh": rt}[which]
		res, err := (&http.Client{Transport: &http.Transport{}}).PostForm(e.url+"/api/_c/oauth/v1/revoke",
			url.Values{"token": {tok}, "client_id": {CLIClientId}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("/revoke %s: %d", which, res.StatusCode)
		}
		if _, err := e.tk.Verify(access); err == nil {
			t.Fatalf("/revoke %s left the access token", which)
		}
		if st, _ := refresh(t, e, rt); st != 400 {
			t.Fatalf("/revoke %s left the refresh token", which)
		}
	}

	// expired, then cleaned up by the nightly job: the refresh token still works
	access, rt := pair(t, e, "code-expired")
	rec, err := e.tk.Get(tokenId(access))
	if err != nil {
		t.Fatal(err)
	}
	rec.Set("expires", time.Now().Add(-time.Minute).UTC())
	if err := e.app.Save(rec); err != nil {
		t.Fatal(err)
	}
	if n, err := e.tk.DeleteExpired(); err != nil || n != 1 {
		t.Fatalf("DeleteExpired: %d %v", n, err)
	}
	if st, out := refresh(t, e, rt); st != 200 {
		t.Fatalf("refresh after expiry: %d %v", st, out)
	}
}

// holdDeletes makes the first n deletes of codes rows (if any go through record hooks) wait until n have started,
// so concurrent redemptions have all read the row before any of them removes it. It gives up waiting after a second:
// a redemption that claims the row without a record delete never arrives here.
func holdDeletes(e *env, n int) {
	var mu sync.Mutex
	arrived := 0
	all := make(chan struct{})
	e.app.OnRecordDelete(CodesCollectionId).BindFunc(func(re *core.RecordEvent) error {
		mu.Lock()
		arrived++
		if arrived == n {
			close(all)
		}
		mu.Unlock()
		select {
		case <-all:
		case <-time.After(time.Second):
		}
		return re.Next()
	})
}

// redeemTwice sends the same grant twice at once and returns how many got tokens.
func redeemTwice(t *testing.T, e *env, form url.Values) int {
	t.Helper()
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if st, out := postToken(t, e.url, form); st == 200 && out["access_token"] != nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return ok
}

func TestCodeRedeemedOnce(t *testing.T) {
	e := newEnv(t, OAuthConfig{})
	holdDeletes(e, 2)
	verifier, challenge := pkce()
	seedCode(t, e, KindCode, "the-code", map[string]any{"redirect_uri": testRedirect, "challenge": challenge})
	n := redeemTwice(t, e, url.Values{"grant_type": {"authorization_code"}, "code": {"the-code"},
		"redirect_uri": {testRedirect}, "client_id": {CLIClientId}, "code_verifier": {verifier}})
	if n != 1 {
		t.Fatalf("one code gave %d token pairs", n)
	}
}

func TestDeviceCodeRedeemedOnce(t *testing.T) {
	e := newEnv(t, OAuthConfig{})
	holdDeletes(e, 2)
	seedCode(t, e, KindDevice, "the-device-code", map[string]any{"status": StatusApproved, "user_code": "ABCDEFGH"})
	n := redeemTwice(t, e, url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"},
		"device_code": {"the-device-code"}, "client_id": {CLIClientId}})
	if n != 1 {
		t.Fatalf("one approved device code gave %d token pairs", n)
	}
}
