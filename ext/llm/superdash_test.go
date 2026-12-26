package llm_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"pocketone.dev/ext/access"
	"pocketone.dev/ext/contracts/types/llm/call/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/llm"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

// dashKey is a key fakeCloud takes too: long enough that a page can't have it by chance, as part of a nonce say.
const dashKey = "hush-hush-key"

// dash is an app with Superdash and ext/llm, without a provider.
func dash(t *testing.T) (s *superdashtest.Site, super func(*http.Request)) {
	t.Helper()
	s = superdashtest.New(t, nil, kv.New(), access.New(), settings.New(), llm.New())
	return s, s.SignedIn(devusers.SuperuserEmail)
}

func savedSettings(t *testing.T, s *superdashtest.Site) llm.Settings {
	t.Helper()
	got, err := llm.LoadSettings(s.App)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// addCall writes a ledger row, made ago before now.
func addCall(s *superdashtest.Site, ago time.Duration, data map[string]any) string {
	s.T.Helper()
	r := s.Add(llm.LedgerCollection, data)
	if _, err := s.App.DB().NewQuery("UPDATE _llm_calls SET created = {:at} WHERE id = {:id}").
		Bind(map[string]any{"at": time.Now().Add(-ago).UTC().Format("2006-01-02 15:04:05.000Z"), "id": r.Id}).Execute(); err != nil {
		s.T.Fatal(err)
	}
	return r.Id
}

func TestDashSuperusersOnly(t *testing.T) {
	s, super := dash(t)
	withFakeCloud(t, s.App)
	st := savedSettings(t, s)
	st.Providers[0].Key, st.Limits = dashKey, []llm.Limit{{Scope: "app", Window: "day", Metric: "calls", Amount: 1}}
	if err := llm.SaveSettings(s.App, st); err != nil {
		t.Fatal(err)
	}
	call := addCall(s, 0, map[string]any{"kind": "text", "model": "fake/chat-1"})
	limit := regexp.MustCompile(`/_/llm/limits/edit/\w+`).FindString(s.Page("/_/llm/limits", super, 200, nil, nil))
	user := s.SignedIn(devusers.UserEmail)
	for _, at := range []string{"/_/llm/", "/_/llm/calls/" + call, "/_/llm/providers", "/_/llm/providers/new", "/_/llm/providers/edit/fake", "/_/llm/providers/test/fake", "/_/llm/models/about?kind=text&id=fake/chat-1",
		"/_/llm/providers/remove/fake", "/_/llm/models", "/_/llm/limits", "/_/llm/limits/new", limit, strings.Replace(limit, "edit", "remove", 1)} {
		s.Page(at, super, 200, nil, []string{dashKey})
		s.Page(at, user, 404, nil, nil)
	}
	for _, at := range []string{"/_/llm/calls/nope", "/_/llm/providers/edit/nope", "/_/llm/providers/test/nope", "/_/llm/providers/remove/nope", "/_/llm/limits/edit/nope",
		"/_/llm/limits/remove/nope", "/_/llm/limits/new?scope=nope"} {
		s.Page(at, super, 404, nil, nil)
	}
}

func TestDashUsage(t *testing.T) {
	s, super := dash(t)
	s.Page("/_/llm/", super, 200, []string{"No AI provider yet.", `href="/_/llm/providers/new"`}, []string{"Latest calls</h2>", `role="alert"`, "$0.00", ">30 days<"})
	withFakeCloud(t, s.App)
	s.Page("/_/llm/", super, 200, []string{"No calls yet."}, []string{"Add provider", ">30 days<"})

	user, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	subject := "user:users/" + user.Id
	id := addCall(s, 0, map[string]any{"kind": "text", "model": "fake/<b>", "subject": subject, "via": "go", "input": 1200, "cached": 200, "output": 34, "cost": 1500000, "estimated": true})
	refused := addCall(s, 0, map[string]any{"kind": "image", "model": "fake/draw", "subject": "guest:abcdefghijkl", "via": "http", "refused": "limit reached: <each> guest"})
	addCall(s, 3*24*time.Hour, map[string]any{"kind": "speech", "model": "fake/say", "subject": "user:gone/xyz", "seconds": 12.4, "cost": 2000})
	addCall(s, 100*24*time.Hour, map[string]any{"kind": "video", "model": "fake/film", "cost": 9000000})

	const at = "/_/llm/?"
	s.Page(at, super, 200, []string{"<strong>$1.50</strong>", "Dollars by day", "<code>fake/&lt;b&gt;</code>", "1,200 in, 34 out", "≈ $1.50", "12 seconds", "$0.0020",
		"limit reached: &lt;each&gt; guest", "Guest abcdefgh<", "<small>1 refused</small>", "<strong>1,234</strong>", ">" + devusers.UserEmail + "</a>", "/_/collections/users/records/" + user.Id, ">xyz</span>", "/_/llm/calls/" + id},
		[]string{"fake/film", "<b>", "Only the first"})
	s.Page(at+"period=today", super, 200, []string{"fake/draw"}, []string{"fake/say", `class="chart"`})
	s.Page(at+"period=12m&show=calls", super, 200, []string{"$10.50", "Calls by month", "fake/film", "1 call<", "The app itself"}, nil)
	s.Page(at+"show=tokens", super, 200, []string{"Tokens by day", "1,234 tokens"}, nil)
	s.Page(at+"by=kind", super, 200, []string{"<td>Pictures</td>", "<td>Text</td>"}, nil)
	s.Page(at+"by=subject", super, 200, []string{`<th scope="col">Person</th><th scope="col" class="num line">Spent</th>`}, nil)
	s.Page(at+"by=day", super, 200, []string{"<td>" + time.Now().UTC().Format("Jan 2") + "</td>"}, nil)
	s.Page(at+"status=refused", super, 200, []string{"/_/llm/calls/" + refused}, []string{"/_/llm/calls/" + id})
	s.Page(at+"status=ok&period=nope", super, 200, []string{"/_/llm/calls/" + id}, []string{"/_/llm/calls/" + refused})

	s.Page("/_/llm/calls/"+id, super, 200, []string{"fake/&lt;b&gt;", "1,200, 200 of them cached", "$1.50, worked out from", "The app&#39;s own code", devusers.UserEmail}, []string{"Refused"})
	s.Page("/_/llm/calls/"+refused, super, 200, []string{"Refused: limit reached: &lt;each&gt; guest", "Pictures", "The HTTP API"}, []string{"Cost"})

	for range 20 {
		addCall(s, time.Hour*48, map[string]any{"kind": "text", "model": "fake/many"})
	}
	s.Page(at, super, 200, []string{"Page 1 of 2", "/_/llm/calls/" + id}, nil)
	s.Page(at+"page=2", super, 200, []string{"Page 2 of 2", "fake/say"}, []string{"/_/llm/calls/" + id})
	s.Page(at+"status=refused&period=today&page=9", super, 200, []string{"/_/llm/calls/" + refused}, nil)
}

// A period without calls says so, and still lets another be chosen.
func TestDashNoCallsInPeriod(t *testing.T) {
	s, super := dash(t)
	addCall(s, 100*24*time.Hour, map[string]any{"kind": "text", "model": "fake/old"})
	s.Page("/_/llm/", super, 200, []string{"No calls in this period.", "period=12m"}, []string{"No AI provider yet.", "Latest calls</h2>"})
	s.Page("/_/llm/?period=12m", super, 200, []string{"fake/old"}, nil)
}

// More than a few models are behind a line that opens.
func TestDashManyModels(t *testing.T) {
	s, super := dash(t)
	for i := range 10 {
		addCall(s, 0, map[string]any{"kind": "text", "model": fmt.Sprintf("fake/m%d", i), "cost": 1000 * (10 - i)})
	}
	page := s.Page("/_/llm/", super, 200, []string{"<summary>2 more</summary>"}, []string{"Only the first"})
	if more := strings.Index(page, "<summary>2 more"); strings.Index(page, "fake/m7<") > more || strings.Index(page, "fake/m8<") < more {
		t.Error("the dearest models aren't the ones in view")
	}
}

func TestDashNothingSpent(t *testing.T) {
	s, super := dash(t)
	addCall(s, 0, map[string]any{"kind": "text", "model": "fake/free"})
	s.Page("/_/llm/", super, 200, []string{"Nothing spent in this period."}, []string{`class="chart"`})
	s.Page("/_/llm/?show=tokens", super, 200, []string{"Nothing in this period."}, nil)
	s.Page("/_/llm/?status=refused", super, 200, []string{"None in this period."}, nil)
}

func TestDashProviders(t *testing.T) {
	s, super := dash(t)
	cloud := httptest.NewServer(&fakeCloud{})
	defer cloud.Close()
	const list = "/_/llm/providers"
	s.Page(list, super, 200, []string{"No AI providers yet."}, nil)
	s.Page(list+"/new", super, 200, []string{`href="?type=vultr"`, "Cloudflare Workers AI", "OpenAI-compatible API"}, []string{`name="key"`})
	s.Page(list+"/new?type=cloudflare", super, 200, []string{"Account ID", "API token", "Workers AI permission", `value="cf"`}, []string{"Endpoint"})
	s.Page(list+"/new?type=vultr", super, 200, []string{"Leave it empty for https://api.vultrinference.com/v1", `value="vultr"`}, []string{"Account ID"})

	// a refusal keeps what was typed, except the key
	add := list + "/new?type=openai"
	page := s.Refused(s.Do("POST", add, s.Form(add, super).With("name", "a/<b>", "endpoint", cloud.URL+"/v1", "key", dashKey), super), "lowercase letters")
	if !strings.Contains(page, `value="a/&lt;b&gt;"`) || !strings.Contains(page, `value="`+cloud.URL) || strings.Contains(page, dashKey) || !strings.Contains(page, "Enter it again") {
		t.Errorf("refused:\n%s", page)
	}
	s.Refused(s.Do("POST", list+"/new?type=vultr", s.Form(list+"/new?type=vultr", super).With(), super), "enter its API key")

	// Test tries what's typed and saves nothing
	try := func(at string, pairs ...string) string {
		t.Helper()
		return s.Body(s.Do("POST", at, s.Form(at, super).With(append(pairs, "action", "test")...), super))
	}
	if page := try(add, "endpoint", cloud.URL+"/v1", "key", dashKey); !strings.Contains(page, "The provider answered with this key.") || strings.Contains(page, dashKey) {
		t.Errorf("a test that passes:\n%s", page)
	}
	if page := try(add, "endpoint", cloud.URL+"/v1", "key", "wrong"); !strings.Contains(page, "bad key") {
		t.Errorf("a test that fails:\n%s", page)
	}
	if page := try(add, "endpoint", "ftp://x"); !strings.Contains(page, "must start with http://") {
		t.Errorf("a test that's refused:\n%s", page)
	}
	if n := len(savedSettings(t, s).Providers); n != 0 {
		t.Fatalf("%d saved", n)
	}

	s.Saved(s.Do("POST", add, s.Form(add, super).With("endpoint", cloud.URL+"/v1/", "key", dashKey), super))
	if p := savedSettings(t, s).Providers; len(p) != 1 || p[0] != (llm.Provider{Name: "openai", Type: "openai", Endpoint: cloud.URL + "/v1", Key: dashKey}) {
		t.Fatalf("saved %+v", p)
	}
	s.Page(add, super, 200, []string{`value="openai2"`}, nil)
	s.Page(list, super, 200, []string{"openai/…", "OpenAI-compatible API", "••••", "/_/llm/providers/test/openai", "/_/llm/providers/remove/openai"}, []string{"No key", dashKey})
	if page := s.Body(s.Do("POST", list+"/test/openai", url.Values{}, super)); !strings.Contains(page, "The provider answered with this key.") {
		t.Errorf("testing a saved one:\n%s", page)
	}

	// editing keeps the key for the same place, and never takes it to another
	edit := list + "/edit/openai"
	s.Page(edit, super, 200, []string{"enter the key again"}, []string{dashKey, "remove.key"})
	if page := try(edit); !strings.Contains(page, "answered with this key") {
		t.Errorf("testing with the saved key:\n%s", page)
	}
	s.Saved(s.Do("POST", edit, s.Form(edit, super).With(), super))
	if p := savedSettings(t, s).Providers[0]; p.Key != dashKey {
		t.Fatalf("the key went: %+v", p)
	}
	stale := s.Form(edit, super)
	res := s.Do("POST", edit, s.Form(edit, super).With("endpoint", "https://elsewhere.example/v1"), super)
	s.Saved(res)
	s.Page(list, superdashtest.After(super, res), 200, []string{"openai has no key now", "No key"}, nil)
	if p := savedSettings(t, s).Providers[0]; p.Key != "" || p.Endpoint != "https://elsewhere.example/v1" {
		t.Fatalf("moved: %+v", p)
	}
	again := s.Refused(s.Do("POST", edit, stale.With("name", "mine"), super), "Someone else changed this")
	s.Saved(s.Do("POST", edit, superdashtest.ReadForm(t, again).With("key", "k2"), super))
	if p := savedSettings(t, s).Providers[0]; p.Name != "mine" || p.Key != "k2" || p.Endpoint != cloud.URL+"/v1" {
		t.Fatalf("saved the second time: %+v", p)
	}
	s.Refused(s.Do("POST", edit, stale.With(), super), "removed or renamed somewhere else")

	// another type: a name of its own when the old one was the type's, and no endpoint or key
	s.Page(list+"/edit/mine?type=", super, 200, []string{`href="?type=openrouter"`}, nil)
	at := list + "/edit/mine?type=cloudflare"
	s.Page(at, super, 200, []string{`value="mine"`, "Not set"}, []string{cloud.URL})
	s.Saved(s.Do("POST", at, s.Form(at, super).With("account", "acc", "key", "k3"), super))
	if p := savedSettings(t, s).Providers[0]; p != (llm.Provider{Name: "mine", Type: "cloudflare", Account: "acc", Key: "k3"}) {
		t.Fatalf("another type: %+v", p)
	}

	remove := list + "/remove/mine"
	s.Page(remove, super, 200, []string{"mine/…", "its key is deleted"}, nil)
	s.Saved(s.Do("POST", remove, url.Values{}, super))
	if n := len(savedSettings(t, s).Providers); n != 0 {
		t.Errorf("%d left", n)
	}
}

// openRouter answers like OpenRouter's model list.
const openRouter = `{"data":[
	{"id":"big/one","name":"Big <One> 70B","description":"Writes & reads","context_length":131072,"architecture":{"input_modalities":["text"],"output_modalities":["text"]},"pricing":{"prompt":"0.000003","completion":"0.000015"},"supported_parameters":["tools"]},
	{"id":"small/one","name":"Small One","architecture":{"input_modalities":["text"],"output_modalities":["text"]},"pricing":{"prompt":"0.00000005","completion":"0.0000001"}}]}`

func TestDashModels(t *testing.T) {
	s, super := dash(t)
	const at = "/_/llm/models"
	s.Page(at, super, 200, []string{"No models yet.", "Add provider"}, []string{"<table"})
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, openRouter) }))
	defer or.Close()
	down := httptest.NewServer(nil)
	down.Close()
	withFakeCloud(t, s.App)
	st := savedSettings(t, s)
	st.Providers = append(st.Providers, llm.Provider{Name: "or", Type: llm.TypeOpenRouter, Endpoint: or.URL, Key: "hush-or-key"}, llm.Provider{Name: "gone", Type: llm.TypeOpenAI, Endpoint: down.URL})
	if err := llm.SaveSettings(s.App, st); err != nil {
		t.Fatal(err)
	}
	addCall(s, 0, map[string]any{"kind": "text", "model": "fake/chat-1", "input": 500000, "output": 500000, "cost": 250000})
	page := s.Page(at, super, 200, []string{"4 models", "Big &lt;One&gt; 70B", "<small>or/big/one</small>", "$3.00 in · $15.00 out", "per 1M tokens", "128K context",
		"$0.250/1M tokens", "over 1 call", "measured", "Unknown", "<strong>gone</strong> didn't list its models"}, []string{"<One>", "hush-or-key"})
	last := -1
	for _, id := range []string{"or/small/one", "fake/chat-1", "or/big/one", "fake/chat-2"} { // cheapest first, unknown last
		i := strings.Index(page, "<small>"+id)
		if i < last {
			t.Errorf("%s is out of place", id)
		}
		last = i
	}
	page = s.Page(at+"?sort=name&q=ONE", super, 200, []string{"2 models", `value="ONE"`}, []string{"chat-1"})
	if strings.Index(page, "or/big/one") > strings.Index(page, "or/small/one") {
		t.Error("not by name")
	}
	s.Page(at+"?kind=embed", super, 200, []string{"1 model<", "fake/text-embedding-3-small", `value="embed" selected`}, nil)
	s.Page(at+"?q=nothing", super, 200, []string{"No models match."}, nil)
	s.Page(at+"?provider=or", super, 200, []string{"2 models", `value="or" selected`}, []string{"chat-1"})

	// a model's own page
	const about = at + "/about?kind=text&id="
	s.Page(about+"or/big/one", super, 200, []string{"Big &lt;One&gt; 70B", "Writes &amp; reads", "$3.00 in · $15.00 out per 1M tokens", "131,072 tokens", `data-copy="or/big/one"`}, []string{"<One>", "hush-or-key"})
	s.Page(about+"fake/chat-1", super, 200, []string{"$0.250/1M tokens over 1 call", "what this app was billed"}, nil)
	s.Page(about+"or/nope", super, 404, nil, nil)
	s.Page(at+"/about?kind=nope&id=or/big/one", super, 404, nil, nil)
	for _, k := range []string{llmcalltypesv1.KindImage, llmcalltypesv1.KindSpeech, llmcalltypesv1.KindTranscribe, llmcalltypesv1.KindAlign, llmcalltypesv1.KindMusic, llmcalltypesv1.KindVideo} {
		s.Page(at+"?kind="+k, super, 200, nil, nil)
	}
}

func TestDashLimits(t *testing.T) {
	s, super := dash(t)
	withFakeCloud(t, s.App)
	const list = "/_/llm/limits"
	s.Page(list, super, 200, []string{"No limit: the app can spend any amount.", "No limit of their own.", "Off: guests&#39; calls are refused", "Allow guests", `href="/_/llm/limits/new?scope=guests"`}, nil)

	add := func(scope string, pairs ...string) {
		t.Helper()
		at := list + "/new?scope=" + scope
		s.Saved(s.Do("POST", at, s.Form(at, super).With(pairs...), super))
	}
	add("guests", "kind", "text")
	s.Page(list, super, 200, []string{"All guests together: $1.00 a day, only Text", "count only some kinds or models", `href="/_/llm/limits/new?scope=guest"`}, []string{"Off: guests"})
	add("guest", "scope", "guests", "amount", "0.015", "window", "month")
	add("app", "metric", "calls", "amount", "4")
	add("app", "metric", "calls", "amount", "1", "model", "fake/chat-1")
	add("user", "metric", "output", "amount", "200000")
	add("user", "amount", "0")
	if got := savedSettings(t, s); len(got.Limits) != 6 || got.Providers[0].Key != "k1" || got.Limits[3] != (llm.Limit{Scope: "app", Window: "day", Metric: "calls", Amount: 1, Model: "fake/chat-1"}) {
		t.Fatalf("saved %+v", got)
	}
	if err := complete(s.App, ""); err != nil {
		t.Fatal(err)
	}
	page := s.Page(list, super, 200, []string{"All guests together: $0.015 a month", "4 calls a day", "1 call used today, 3 calls left.", `<progress value="0.25"`, "1 call a day, only fake/chat-1",
		"1 call used today. Calls are refused until 00:00 UTC.", "Each user: 200,000 output tokens a day", "Refuses every call it counts."}, []string{"count only some kinds", "No limit"})
	links := regexp.MustCompile(`/_/llm/limits/edit/(\w+)">4 calls`).FindStringSubmatch(page)
	edit := list + "/edit/" + links[1]

	// a refusal keeps what was typed
	page = s.Refused(s.Do("POST", edit, s.Form(edit, super).With("amount", "2.5", "model", "no<slash"), super), "whole numbers")
	if !strings.Contains(page, `value="2.5"`) || !strings.Contains(page, "no&lt;slash") || !strings.Contains(page, "<details open>") || strings.Contains(page, "limit 3") {
		t.Errorf("refused:\n%s", page)
	}
	s.Refused(s.Do("POST", edit, s.Form(edit, super).With("amount", "many"), super), "Check the fields below")
	stale := s.Form(edit, super)
	s.Saved(s.Do("POST", edit, s.Form(edit, super).With("amount", "7"), super))
	if l := savedSettings(t, s).Limits; len(l) != 6 || l[2].Amount != 7 {
		t.Fatalf("edited %+v", l)
	}
	s.Refused(s.Do("POST", edit, stale.With("amount", "9"), super), "changed or removed somewhere else")

	page = s.Page(list, super, 200, nil, nil)
	remove := list + "/remove/" + regexp.MustCompile(`/_/llm/limits/edit/(\w+)">7 calls`).FindStringSubmatch(page)[1]
	s.Page(remove, super, 200, []string{"<strong>7 calls a day</strong>"}, nil)
	s.Saved(s.Do("POST", remove, url.Values{}, super))
	for _, l := range savedSettings(t, s).Limits {
		if l.Amount == 7 {
			t.Error("still there")
		}
	}
}

// The home page has this month's costs once there are any.
func TestSuperdashHome(t *testing.T) {
	t.Parallel()
	s, super := dash(t)
	s.Page("/_/", super, 200, nil, []string{"Spent this month"})
	addCall(s, 0, map[string]any{"kind": "text", "model": "fake/m", "input": 10, "cost": 1_250_000})
	addCall(s, 0, map[string]any{"kind": "text", "model": "fake/m", "refused": "limit"})
	addCall(s, 40*24*time.Hour, map[string]any{"kind": "text", "model": "fake/m", "cost": 9_000_000})
	s.Page("/_/", super, 200, []string{"Spent this month", "<strong>$1.25</strong>", "1 call, 1 refused"}, nil)
}
