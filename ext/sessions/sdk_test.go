package sessions_test

import (
	"context"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"
)

// Node 22 with EventSource and the published PocketBase SDK are external
// test dependencies. The release run installs them before running this test.
func TestJavaScriptSDK(t *testing.T) {
	f := newFixture(t)
	runSDK(t, f, "managed")
	f.count(t, 0)
}

func TestNativeSDKControl(t *testing.T) {
	runSDK(t, start(t, nil), "native")
}

func runSDK(t *testing.T, f *fixture, mode string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("requires Node 22 and pocketbase")
	}
	if err := exec.Command(node, "-e", "require.resolve('pocketbase')").Run(); err != nil {
		t.Skip("requires pocketbase JS SDK")
	}
	srv := httptest.NewServer(f.handler)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--experimental-eventsource", "testdata/sdk.mjs", srv.URL, mode)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("SDK: %v\n%s", err, out)
	}
}
