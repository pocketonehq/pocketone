package litestream

import (
	"context"
	"strings"

	litestreamv1 "pocketone.dev/ext/contracts/litestream/v1"
	"pocketone.dev/ext/extkit"
)

// provider is litestream/v1 over one app's history.
type provider struct{ a *appHistory }

func (r provider) Status(ctx context.Context, _ extkit.Auth) (litestreamv1.Status, error) {
	st, err := r.a.Status(ctx)
	if err != nil {
		return litestreamv1.Status{}, err
	}
	out := litestreamv1.Status{Retention: st.Retention, Destination: st.Destination, Label: st.Label, Size: st.Size,
		Restoring: st.Restoring || st.Pending != nil}
	if st.Window != nil {
		out.Window = &litestreamv1.Window{Earliest: st.Window.Earliest, Latest: st.Window.Latest}
	}
	if lr := st.LastRestore; lr != nil {
		out.Last = &litestreamv1.Restored{At: lr.At, Done: lr.RestoredAt, Error: lr.Error}
	}
	return out, nil
}

func (r provider) Restore(ctx context.Context, _ extkit.Auth, in litestreamv1.RestoreInput) (litestreamv1.RestoreResult, error) {
	if err := r.a.Restore(ctx, in.At); err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "already running"):
			return litestreamv1.RestoreResult{}, litestreamv1.ErrBusy
		case strings.Contains(msg, "no history") || strings.HasPrefix(msg, "history starts"):
			return litestreamv1.RestoreResult{}, &extkit.Error{Code: litestreamv1.ErrNoHistory.Code, Message: msg, Status: litestreamv1.ErrNoHistory.Status}
		}
		return litestreamv1.RestoreResult{}, &extkit.Error{Code: "bad_request", Message: msg, Status: 400}
	}
	return litestreamv1.RestoreResult{Restoring: true, Message: "restoring; the app restarts to apply it"}, nil
}
