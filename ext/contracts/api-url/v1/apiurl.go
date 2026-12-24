// Package apiurlv1 is the api-url/v1 contract: the address this app's API is reached at, for an app whose Application
// URL is a separate site. An extension that builds a link or a webhook address to the app asks [Base] for it, so an
// admin sets the address once.
package apiurlv1

import (
	"net/url"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Address keeps the app's API URL.
type Address interface {
	// Get returns the address an admin set, without a trailing slash, or "" when none is set (the Application URL
	// reaches the API).
	Get() (string, error)
}

// Contract is api-url/v1.
var Contract = extkit.NewContract[Address]("api-url/v1", extkit.One)

// Get returns the API URL an admin set, or "" when none is set or nothing provides the contract.
func Get(app core.App) (string, error) {
	a, ok := Contract.Of(app)
	if !ok {
		return "", nil
	}
	return a.Get()
}

// Base returns the base of a URL that has to reach this app's API, without a trailing slash: the API URL, else the
// Application URL.
func Base(app core.App) (string, error) {
	u, err := Get(app)
	if err != nil {
		return "", err
	}
	if u == "" {
		u = strings.TrimRight(app.Settings().Meta.AppURL, "/")
	}
	return u, nil
}

// Use is something an extension builds from [Base].
type Use struct {
	Extension string // its name
	Text      string // a sentence up to the address: "Webhook URLs start with"
}

const storeKey = "api-url/v1.uses"

type registry struct {
	mu   sync.Mutex
	uses []Use
}

func registryOf(app core.App) *registry {
	return app.Store().GetOrSet(storeKey, func() any { return &registry{} }).(*registry)
}

// AddUse has the provider say on the extension's settings page what the address is used for there, with the address and
// a link to change it. Call it in Register.
func AddUse(app core.App, u Use) {
	r := registryOf(app)
	r.mu.Lock()
	r.uses = append(r.uses, u)
	r.mu.Unlock()
}

// Uses are the uses added, in order (for providers).
func Uses(app core.App) []Use {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Use(nil), r.uses...)
}

// Clean checks an address a person typed and returns it without spaces around it or a trailing slash. "" stays "".
func Clean(address string) (string, error) {
	address = strings.TrimRight(strings.TrimSpace(address), "/")
	if address == "" {
		return "", nil
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || strings.ContainsAny(address, "?#") {
		return "", &extkit.Error{Code: "bad_request", Message: "API URL must be an http(s) address, such as https://api.example.com", Status: 400}
	}
	return address, nil
}
