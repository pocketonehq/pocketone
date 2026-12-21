package apitokens

import (
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	issuev1 "pocketone.dev/ext/contracts/api-tokens/issue/v1"
)

// issuing is api-tokens.issue/v1 over this app's tokens: another extension (the OAuth server) issues and revokes
// tokens for an account.
type issuing struct {
	t *Tokens

	mu       sync.RWMutex
	onRevoke []func(tx core.App, tokenID string) error
}

func (i *issuing) Issue(owner *core.Record, opts issuev1.Options) (issuev1.Issued, error) {
	secret, rec, err := i.t.Create(owner, CreateOptions{
		Name: opts.Name, Scopes: opts.Scopes, Expires: opts.Expires, ClientId: opts.ClientID, Audience: opts.Audience,
	})
	if err != nil {
		return issuev1.Issued{}, err
	}
	info := &Info{Token: rec, Owner: owner, Scopes: scopesOf(rec), Audience: rec.GetString("audience")}
	out := issuev1.Issued{Secret: secret, Grant: info.grant()}
	if exp := rec.GetDateTime("expires"); !exp.IsZero() {
		out.Expires = exp.Time()
	}
	return out, nil
}

func (i *issuing) Revoke(id string) error { return i.t.Revoke(id) }

func (i *issuing) CanOwn(c *core.Collection) bool { return i.t.AllowedCollection(c) }

func (i *issuing) OnRevoke(fn func(tx core.App, tokenID string) error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.onRevoke = append(i.onRevoke, fn)
}

// bind runs the OnRevoke callbacks in the transaction that deletes a token (every way of deleting one: Revoke,
// RevokeAll, the records API, the superuser UI, its owner's deletion), except when DeleteExpired clears out one that
// expired.
func (i *issuing) bind(app core.App) {
	app.OnRecordDelete(CollectionId).BindFunc(func(e *core.RecordEvent) error {
		i.mu.RLock()
		fns := append([]func(core.App, string) error(nil), i.onRevoke...)
		i.mu.RUnlock()
		if len(fns) == 0 {
			return e.Next()
		}
		orig := e.App
		defer func() { e.App = orig }()
		return e.App.RunInTransaction(func(tx core.App) error {
			e.App = tx
			if err := e.Next(); err != nil {
				return err
			}
			if i.t.deletingExpired(e.Record.Id) {
				return nil
			}
			for _, fn := range fns {
				if err := fn(tx, e.Record.Id); err != nil {
					return err
				}
			}
			return nil
		})
	})
}
