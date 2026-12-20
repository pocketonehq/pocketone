package mothership_test

import (
	"context"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	resolvev1 "pocketone.dev/ext/contracts/instance/resolve/v1"
	sourcev1 "pocketone.dev/ext/contracts/instance/source/v1"
	watchv1 "pocketone.dev/ext/contracts/instance/watch/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/mothership"
)

// fixedResolver answers every hostname with the same instance, at once.
type fixedResolver struct{}

func (fixedResolver) Resolve(_ context.Context, q resolvev1.Query) (resolvev1.Resolution, error) {
	return resolvev1.Resolution{Instance: &sourcev1.Instance{ID: "i1", Hosts: []string{q.Host}}, Deps: []string{"rec:i1"}}, nil
}
func (fixedResolver) Standing(context.Context, string) (resolvev1.Standing, error) {
	return resolvev1.Standing{}, nil
}
func (fixedResolver) Edges(context.Context) (resolvev1.EdgeList, error) {
	return resolvev1.EdgeList{}, nil
}
func (fixedResolver) Touches(context.Context, *core.Record) ([]string, error) { return nil, nil }

// An edge unwatches a hostname (async) when a change arrives for one its cache dropped; if it asks for the hostname
// again before that unwatch lands, the stale unwatch must not drop the new follow, or the edge serves its cached
// answer and never hears of a change again.
func TestStaleUnwatchKeepsNewerWatch(t *testing.T) {
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.ResetBootstrapState() })
	resolvev1.Contract.Provide(app, fixedResolver{})
	on := true
	if err := (&mothership.Server{Enabled: &on}).Register(app, nil); err != nil {
		t.Fatal(err)
	}
	w := watchv1.Contract.Must(app)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	su := extkit.Auth{Kind: "superuser"}
	st, err := w.Stream(ctx, su, watchv1.StreamInput{Edge: "e1"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	events := make(chan watchv1.Event, 16)
	go st.Run(ctx, func(ev any) error {
		if e, ok := ev.(watchv1.Event); ok && (e.Kind == watchv1.KindHello || e.Kind == watchv1.KindHost) {
			events <- e
		}
		return nil
	})
	next := func(kind string) watchv1.Event {
		t.Helper()
		select {
		case e := <-events:
			if e.Kind != kind {
				t.Fatalf("got a %s event, want %s", e.Kind, kind)
			}
			return e
		case <-time.After(5 * time.Second):
			t.Fatalf("no %s event", kind)
		}
		return watchv1.Event{}
	}
	conn := next(watchv1.KindHello).Conn
	const host = "a.example.test"

	if _, err := w.Watch(ctx, su, watchv1.WatchInput{Conn: conn, Host: host}); err != nil {
		t.Fatal(err)
	}
	first := next(watchv1.KindHost) // the event the edge's stale unwatch answers
	if _, err := w.Watch(ctx, su, watchv1.WatchInput{Conn: conn, Host: host}); err != nil {
		t.Fatal(err)
	}
	second := next(watchv1.KindHost)
	if first.Watch == 0 || second.Watch <= first.Watch {
		t.Fatalf("host events carry Watch %d then %d; want increasing numbers", first.Watch, second.Watch)
	}

	res, err := w.Unwatch(ctx, su, watchv1.UnwatchInput{Conn: conn, Host: host, Watch: first.Watch})
	if err != nil {
		t.Fatal(err)
	}
	if res.Removed {
		t.Fatal("a stale unwatch dropped the follow a newer Watch registered")
	}
	res, err = w.Unwatch(ctx, su, watchv1.UnwatchInput{Conn: conn, Host: host, Watch: second.Watch})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Removed {
		t.Fatal("an unwatch for the latest Watch didn't remove the follow")
	}
}
