package sessions_test

import (
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/auth"
	"golang.org/x/oauth2"
)

// Keep the native OAuth exchange and record linking in the request path.
type localProvider struct{ auth.BaseProvider }

func (*localProvider) FetchToken(string, ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "fixture"}, nil
}

func (*localProvider) FetchAuthUser(*oauth2.Token) (*auth.AuthUser, error) {
	return &auth.AuthUser{Id: "fixture-account", Email: email}, nil
}

func TestOAuth(t *testing.T) {
	const provider = "sessionstest"
	auth.Providers[provider] = func() auth.Provider { return &localProvider{} }
	defer delete(auth.Providers, provider)
	f := newFixture(t)
	c := f.user.Collection()
	c.OAuth2.Enabled = true
	c.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: provider, ClientId: "fixture", ClientSecret: "fixture"}}
	check(t, f.Save(c))
	link := core.NewExternalAuth(f.App)
	link.SetCollectionRef(c.Id)
	link.SetRecordRef(memberID)
	link.SetProvider(provider)
	link.SetProviderId("fixture-account")
	check(t, f.Save(link))
	a := f.login(t, "desktop")
	r := f.request("POST", users+"auth-with-oauth2", "", map[string]string{"provider": provider, "code": "test", "codeVerifier": "test", "redirectURL": "https://example.test/callback"}, platform, "desktop")
	tok := r.token(t)
	f.read(tok).want(t, 200)
	f.read(a).want(t, 401)
	require(t, f.row(t, sid(t, f.user, tok)).GetString("platform") == "desktop", "wrong OAuth platform")
}
