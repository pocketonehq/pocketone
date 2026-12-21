package apitokens

import (
	"context"
	"errors"
	"pocketone.dev/ext/contracts/types/grant/v1"

	verifyv1 "pocketone.dev/ext/contracts/api-tokens/verify/v1"
	"pocketone.dev/ext/extkit"
)

// verifier is api-tokens.verify/v1 over this app's tokens: another server (a host in front of this app's accounts)
// checks a token a client handed it.
type verifier struct{ t *Tokens }

func (v verifier) Verify(_ context.Context, _ extkit.Auth, in verifyv1.Input) (granttypesv1.Verification, error) {
	info, err := v.t.Verify(in.Token)
	switch {
	case errors.Is(err, ErrInvalid):
		return granttypesv1.Verification{Reason: granttypesv1.Invalid}, nil
	case errors.Is(err, ErrExpired):
		return granttypesv1.Verification{Reason: granttypesv1.Expired}, nil
	case err != nil:
		return granttypesv1.Verification{}, err
	}
	if in.IP != "" {
		v.t.touch(info.Token, in.IP)
	}
	g := info.grant()
	if g.Scopes == nil {
		g.Scopes = []string{}
	}
	return granttypesv1.Verification{Valid: true, Grant: &g}, nil
}
