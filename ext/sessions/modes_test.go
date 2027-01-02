package sessions_test

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"pocketone.dev/ext/extkit/modetest"
)

func TestModes(t *testing.T) {
	if testing.Short() {
		t.Skip("requires real binaries")
	}
	if os.Getenv("P1_MODETEST_BIN") == "" {
		bin := filepath.Join(t.TempDir(), "pocketone")
		cmd := exec.CommandContext(t.Context(), "go", "build", "-race", "-o", bin, "./testdata/host")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build host: %v\n%s", err, out)
		}
		t.Setenv("P1_MODETEST_BIN", bin)
	}
	inst := func(id string, limit int) modetest.Inst {
		return modetest.Inst{ID: id, Extensions: map[string]any{"sessions": map[string]any{"collections": []string{"_pb_users_auth_"}, "limits": map[string]int{"web": limit}}}}
	}
	top := modetest.Topology{Instances: []modetest.Inst{inst("one", 1), inst("many", 0)}}
	modetest.Run(t, top, modetest.AllApp, func(t *testing.T, w *modetest.World) {
		one, many := w.Instance("one"), w.Instance("many")
		for _, s := range []*modetest.Site{one, many} {
			s.MustJSON("POST", users+"records", s.JWT(), map[string]string{"id": memberID, "email": email, "password": password, "passwordConfirm": password}, 200, nil)
		}
		login := func(s *modetest.Site) string {
			var out struct{ Token string }
			s.MustJSON("POST", users+"auth-with-password", "", map[string]string{"identity": email, "password": password}, 200, &out)
			require(t, out.Token != "", "missing login token")
			return out.Token
		}
		list := func(s *modetest.Site, tok string, n int) []item {
			var out struct{ Items []item }
			s.MustJSON("GET", base+"list", tok, nil, 200, &out)
			if len(out.Items) != n {
				t.Fatalf("got %d items, want %d", len(out.Items), n)
			}
			return out.Items
		}
		a, b := login(one), login(many)
		first, second := siteStream(t, one, a), siteStream(t, many, b)
		x, y := login(one), login(many)
		first(x, 404)
		second(b, 204)
		one.MustJSON("GET", base+"list", a, nil, 401, nil)
		id := list(one, x, 1)[0].ID
		list(many, b, 2)
		list(many, y, 2)
		many.MustJSON("POST", base+"revoke", y, map[string]string{"id": id}, 404, nil)
		one.MustJSON("GET", base+"list", y, nil, 401, nil)
		many.MustJSON("POST", "/api/_c/settings/v1/save", many.JWT(), map[string]any{"extension": "sessions", "values": map[string]int{"web": 2, "desktop": 0, "mobile": 0}}, 200, nil)
		if !one.OnHost() {
			out, err := one.Run("sessions", "--help")
			check(t, err)
			for _, op := range []string{"list-sessions", "end-session", "revoke-session"} {
				require(t, strings.Contains(out, op), "missing CLI command "+op)
			}
			one.Proc.Env = append(one.Proc.Env, "P1_TOKEN="+one.Token())
			out, err = one.Run("sessions", "list-sessions", "--remote=http://"+one.Proc.Addr)
			require(t, err != nil && (strings.Contains(out, "403") || strings.Contains(strings.ToLower(out), "forbidden")), "CLI accepted non-interactive credential")
		}
		var scopes struct{ Values map[string]any }
		many.MustJSON("GET", "/api/_c/settings/v1/get?extension=scopes", many.JWT(), nil, 200, &scopes)
		grants := map[string]bool{}
		for key := range scopes.Values {
			if strings.HasPrefix(key, "row:sessions.") {
				grants[key] = false
			}
		}
		require(t, len(grants) > 0, "missing Sessions grants")
		save := func() {
			many.MustJSON("POST", "/api/_c/settings/v1/save", many.JWT(), map[string]any{"extension": "scopes", "values": grants}, 200, nil)
		}
		save()
		many.MustJSON("GET", base+"list", b, nil, 403, nil)
		list(one, x, 1)
		w.Restart("many")
		many.MustJSON("GET", base+"list", b, nil, 403, nil)
		for key := range grants {
			grants[key] = true
		}
		save()
		list(many, b, 2)
		list(one, x, 1)
		z := login(many)
		list(many, z, 2)
		many.MustJSON("GET", base+"list", b, nil, 401, nil)
		one.MustJSON("POST", base+"logout", x, map[string]string{}, 200, nil)
		list(many, y, 2)
	})
}

// Keep the real SSE connection open while logins replace the first session.
func siteStream(t *testing.T, s *modetest.Site, token string) func(string, int) {
	t.Helper()
	res, err := s.Client().Get(s.URL + "/api/realtime")
	check(t, err)
	t.Cleanup(func() { res.Body.Close() })
	require(t, res.StatusCode == 200, "SSE connection failed")
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() {
		data, ok := strings.CutPrefix(scan.Text(), "data:")
		if !ok {
			continue
		}
		var event struct{ ClientID string }
		check(t, json.Unmarshal([]byte(data), &event))
		require(t, event.ClientID != "", "missing PB_CONNECT")
		subscribe := func(tok string, status int) {
			t.Helper()
			s.MustJSON("POST", "/api/realtime", tok, map[string]any{"clientId": event.ClientID, "subscriptions": []string{"test"}}, status, nil)
		}
		subscribe(token, 204)
		return subscribe
	}
	check(t, scan.Err())
	t.Fatal("no PB_CONNECT")
	return nil
}
