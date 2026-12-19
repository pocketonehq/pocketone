package standard_test

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"
	"pocketone.dev/ext/pocker"
	"pocketone.dev/ext/sandbox"
	"pocketone.dev/ext/standard"
)

// Repro: an old PocketPages 0.x app (pb_hooks/pages + node_modules/pocketpages) started as a Pocker instance, the way
// a PocketHost Pocker edge runs a duplicated sfo-2 instance. POCKETPAGES_APP names a folder holding the app
// (pb_hooks, node_modules, package.json); it is copied into the instance folder.
func TestPocketPages0xOnPocker(t *testing.T) {
	src := os.Getenv("POCKETPAGES_APP")
	if src == "" {
		t.Skip("POCKETPAGES_APP not set")
	}
	root := t.TempDir()
	dst := filepath.Join(root, "a")
	if out, err := exec.Command("cp", "-R", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	_ = os.RemoveAll(filepath.Join(dst, "pb_data"))

	// a Pocker edge installs the egress policy process-wide (pocker.Server.Run): public addresses only
	if os.Getenv("POCKETPAGES_NO_EGRESS") == "" {
		sandbox.InstallEgressPolicy(sandbox.EgressPolicy{})
		t.Cleanup(sandbox.UninstallEgressPolicy)
	}
	secrets := map[string]string{}
	if u := os.Getenv("POCKETPAGES_POCKETBASE_URL"); u != "" {
		secrets["POCKETBASE_URL"] = u
	}
	m := pocker.NewManager(sourcetest.ScopeOf(pocker.Instance{ID: "a", Hosts: []string{"a.test"}, Secrets: secrets}), pocker.ManagerOptions{
		PBRoot:   root,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Standard: standard.New(),
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go m.Run(ctx)
	defer m.Shutdown()
	for deadline := time.Now().Add(10 * time.Second); !m.Ready(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("manager not ready")
		}
	}
	// POCKETPAGES_REQS: one request per line, "GET /path" or "POST /path form=encoded&body=here"
	reqs := strings.Split(strings.TrimSpace(os.Getenv("POCKETPAGES_REQS")), "\n")
	if len(reqs) == 1 && reqs[0] == "" {
		reqs = []string{"GET /", "GET /dyn?x=7"}
	}
	for _, line := range reqs {
		parts := strings.SplitN(strings.TrimSpace(line), " ", 3)
		method, p, form := parts[0], parts[1], ""
		if len(parts) == 3 {
			form = parts[2]
		}
		req := httptest.NewRequest(method, "http://a.test"+p, strings.NewReader(form))
		if form != "" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		body := rec.Body.String()
		if len(body) > 600 {
			body = body[:600] + "..."
		}
		t.Logf("%s %s -> %d %v\n%s", method, p, rec.Code, rec.Header().Get("Location"), body)
	}
	logb, _ := os.ReadFile(filepath.Join(dst, "logs", "exec.log"))
	t.Logf("exec.log:\n%s", logb)
}
