package contracts_test

import (
	"sort"
	"testing"

	"pocketone.dev/ext/extkit"

	_ "pocketone.dev/ext/contracts/api-tokens/verify/v1"
	_ "pocketone.dev/ext/contracts/billing/v1"
	_ "pocketone.dev/ext/contracts/bulkmail/v1"
	_ "pocketone.dev/ext/contracts/cache/clear/v1"
	_ "pocketone.dev/ext/contracts/instance/watch/v1"
	_ "pocketone.dev/ext/contracts/kv/v1"
	_ "pocketone.dev/ext/contracts/litestream/v1"
	_ "pocketone.dev/ext/contracts/llm/align/v1"
	_ "pocketone.dev/ext/contracts/llm/chat/v1"
	_ "pocketone.dev/ext/contracts/llm/embed/v1"
	_ "pocketone.dev/ext/contracts/llm/image/v1"
	_ "pocketone.dev/ext/contracts/llm/ledger/v1"
	_ "pocketone.dev/ext/contracts/llm/music/v1"
	_ "pocketone.dev/ext/contracts/llm/search/v1"
	_ "pocketone.dev/ext/contracts/llm/speech/v1"
	_ "pocketone.dev/ext/contracts/llm/text/v1"
	_ "pocketone.dev/ext/contracts/llm/transcribe/v1"
	_ "pocketone.dev/ext/contracts/llm/video/v1"
	_ "pocketone.dev/ext/contracts/mail/feedback/ses/v1"
	_ "pocketone.dev/ext/contracts/mail/suppression/v1"
	_ "pocketone.dev/ext/contracts/remote/v1"
	_ "pocketone.dev/ext/contracts/settings/v1"
	_ "pocketone.dev/ext/contracts/vacuum/v1"
)

// anyoneOps are the only public operations (no caller, no scope), and why each is safe that way. contractgen makes
// every public op name its proof; this list makes adding one a reviewed decision. An op whose handler needs a caller
// is never public: give it a scope (and owner= or owned= when it acts on one owner's data).
var anyoneOps = map[string]string{
	"billing/v1 checkout":                  "pay-first checkout works signed out; signed in, it only buys for the caller",
	"billing/v1 pay":                       "the processor's checkout page, by checkout id",
	"billing/v1 webhook":                   "the processor calls it; the handler verifies its signature",
	"mail.feedback.ses/v1 sns":             "AWS SNS calls it; the handler verifies the SNS signature and topic",
	"mail.suppression/v1 unsubscribe_page": "the page an email's unsubscribe link opens; the handler checks the signed token and never unsubscribes on GET",
	"mail.suppression/v1 unsubscribe":      "confirms that page, or a provider's one-click POST; the handler checks the signed token",
	"mail.suppression/v1 manage_page":      "the email preferences page a signed link opens; the handler checks the token and changes nothing on GET",
	"mail.suppression/v1 manage":           "saves that page's form; the handler checks the signed token",
	"remote/v1 whoami":                     "discovery: the app's public name and contracts, and only the caller's own identity",
}

func TestAnyoneOpsAreJustified(t *testing.T) {
	seen := map[string]bool{}
	for _, w := range extkit.Wires() {
		for _, op := range w.Ops {
			if !op.Public {
				continue
			}
			key := string(w.ID) + " " + op.Name
			seen[key] = true
			if _, ok := anyoneOps[key]; !ok {
				t.Errorf("%s is public: give it a scope, or add it to anyoneOps with why it's safe", key)
			}
		}
	}
	var stale []string
	for k := range anyoneOps {
		if !seen[k] {
			stale = append(stale, k)
		}
	}
	sort.Strings(stale)
	for _, k := range stale {
		t.Errorf("anyoneOps lists %s, which isn't public (or isn't linked here)", k)
	}
}
