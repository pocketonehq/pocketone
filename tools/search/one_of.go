package search

import (
	"encoding/json"
	"errors"
	"fmt"

	"ganigeorgiev.com/fexpr"
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
)

// PocketOne: buildOneOfExpr asks whether one of the values of a [ResolverResult.OneOf] operand is the other operand.
func buildOneOfExpr(left *ResolverResult, op fexpr.SignOp, right *ResolverResult) (dbx.Expression, error) {
	if op != fexpr.SignAnyEq {
		return nil, fmt.Errorf("only %q works on a list of what the account has, not %q", fexpr.SignAnyEq, op)
	}

	list, other := left, right
	if list.OneOf == nil {
		list, other = right, left
	}
	if other.OneOf != nil {
		return nil, errors.New("two such lists can't be compared")
	}

	raw, err := json.Marshal(list.OneOf)
	if err != nil {
		return nil, err
	}
	placeholder := "oneOf" + security.PseudorandomString(8)

	var expr dbx.Expression = dbx.NewExp(
		fmt.Sprintf("COALESCE(%s, '') IN (SELECT [[value]] FROM json_each({:%s}))", other.Identifier, placeholder),
		mergeParams(other.Params, dbx.Params{placeholder: string(raw)}),
	)
	if other.AfterBuild != nil {
		expr = other.AfterBuild(expr)
	}

	return expr, nil
}
