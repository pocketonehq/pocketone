package settingsv1

import (
	"encoding/json"
	"testing"
)

func TestSecret(t *testing.T) {
	for _, c := range []struct{ values, typed, want string }{
		{`{"key": "new"}`, "new", "new"},
		{`{"key": ""}`, "", "saved"},
		{`{}`, "", "saved"},
		{`{"key": null}`, "", ""},
		{`{"other": null}`, "", "saved"},
	} {
		if got := Secret(json.RawMessage(c.values), "key", c.typed, "saved"); got != c.want {
			t.Errorf("%s: %q, want %q", c.values, got, c.want)
		}
	}
}
