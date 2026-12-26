package llmsearch_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	searchv1 "pocketone.dev/ext/contracts/llm/search/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/llm"
	llmsearch "pocketone.dev/ext/llm-search"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

const secretKey = "sk-never-shown"

// cloud is an AI provider: it embeds texts so that those sharing words are close, and gives every question one answer.
type cloud struct {
	chat map[string]any // the last chat request
	down bool
}

func (c *cloud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	switch {
	case c.down:
		w.WriteHeader(500)
		_, _ = io.WriteString(w, `{"error":{"message":"out of order"}}`)
	case r.URL.Path == "/v1/models":
		_, _ = io.WriteString(w, `{"data":[{"id":"chat-1"},{"id":"chat-2"},{"id":"text-embedding-3-small"},{"id":"text-embedding-3-large"}]}`)
	case r.URL.Path == "/v1/embeddings":
		type vector struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		}
		var out struct {
			Data []vector `json:"data"`
		}
		for i, text := range body["input"].([]any) {
			v := make([]float64, 64)
			for _, word := range strings.Fields(strings.ToLower(text.(string))) {
				h := fnv.New32a()
				_, _ = h.Write([]byte(word))
				v[h.Sum32()%64]++
			}
			out.Data = append(out.Data, vector{i, v})
		}
		_ = json.NewEncoder(w).Encode(out)
	case r.URL.Path == "/v1/chat/completions":
		c.chat = body
		if body["stream"] != true {
			_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"**Nemo** <i>swims</i> [1]"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"**Nemo** "}}]}`+"\n\n"+
			`data: {"choices":[{"delta":{"content":"<i>swims</i> [1]"}}]}`+"\n\n"+
			`data: {"choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`+"\n\ndata: [DONE]\n\n")
	default:
		w.WriteHeader(404)
	}
}

type site struct {
	*superdashtest.Site
	search searchv1.Search
	cloud  *cloud
	super  func(*http.Request)
}

func newSite(t *testing.T) *site {
	s := &site{Site: superdashtest.New(t, nil, settings.New(), kv.New(), llm.New(), llmsearch.New()), cloud: &cloud{}}
	s.search = searchv1.Contract.Must(s.App)
	s.super = s.SignedIn(devusers.SuperuserEmail)
	return s
}

// provider adds the AI provider; without it the app has no models.
func (s *site) provider() {
	s.T.Helper()
	srv := httptest.NewServer(s.cloud)
	s.T.Cleanup(srv.Close)
	if err := llm.SaveSettings(s.App, llm.Settings{Providers: []llm.Provider{{Name: "fake", Type: llm.TypeOpenAI, Endpoint: srv.URL + "/v1", Key: secretKey}}}); err != nil {
		s.T.Fatal(err)
	}
}

func (s *site) bucket(name string) {
	s.T.Helper()
	if _, err := s.search.Ensure(context.Background(), extkit.Internal, searchv1.EnsureInput{Name: name}); err != nil {
		s.T.Fatal(err)
	}
}

func (s *site) add(bucket, name, text string) {
	s.T.Helper()
	if _, err := s.search.Add(context.Background(), extkit.Internal, searchv1.AddInput{Bucket: bucket, Name: name, Text: text}); err != nil {
		s.T.Fatal(err)
	}
}

// sources are a bucket's sources as "name kind documents".
func (s *site) sources(bucket string) string {
	s.T.Helper()
	list, err := s.search.Sources(context.Background(), extkit.Internal, searchv1.BucketRef{Bucket: bucket})
	if err != nil {
		s.T.Fatal(err)
	}
	var out []string
	for _, src := range list.Sources {
		out = append(out, fmt.Sprintf("%s %s %d", src.Name, src.Kind, src.Documents))
	}
	return strings.Join(out, ", ")
}

func (s *site) want(bucket, sources string) {
	s.T.Helper()
	if got := s.sources(bucket); got != sources {
		s.T.Errorf("%s has %q, want %q", bucket, got, sources)
	}
}

func (s *site) page(path string, has, hasNot []string) string {
	s.T.Helper()
	return s.Page("/_/llm-search/"+path, s.super, 200, has, append(hasNot, secretKey))
}

func (s *site) form(path string) *superdashtest.Form {
	s.T.Helper()
	return s.Form("/_/llm-search/"+path, s.super)
}

func (s *site) post(path string, form url.Values) *http.Response {
	s.T.Helper()
	return s.Do("POST", "/_/llm-search/"+path, form, s.super)
}

// answer posts to one of the scripts' endpoints and reads its JSON.
func (s *site) answer(path string, form url.Values, status int) map[string]any {
	s.T.Helper()
	res := s.post(path, form)
	body := s.Body(res)
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil || res.StatusCode != status {
		s.T.Fatalf("%s: status %d, want %d: %s", path, res.StatusCode, status, body)
	}
	return out
}

func TestSuperdashBuckets(t *testing.T) {
	s := newSite(t)
	s.page("", []string{"No buckets yet", "New bucket"}, []string{"Try it"})
	s.page("notice", []string{"There are no embedding models to choose from yet", "Add a provider"}, []string{"<html"})

	res := s.post("new", s.form("new").With("name", "docs", "title", "The <docs>", "description", "Our <b>help</b>"))
	if s.Saved(res) != "docs" {
		t.Errorf("went to %s", res.Header.Get("Location"))
	}
	s.page("", []string{"The &lt;docs&gt;", "Our &lt;b&gt;help&lt;/b&gt;", "Empty", "/_/llm-search/model"}, []string{"The <docs>", "<b>help"})
	s.page("buckets/docs", []string{"The &lt;docs&gt;", "Nothing in this bucket yet"}, []string{"<b>help"})

	page := s.Refused(s.post("new", s.form("new").With("name", "docs", "title", "Kept")), "already a bucket with this name")
	if !strings.Contains(page, `value="Kept"`) {
		t.Errorf("the title was lost\n%s", page)
	}
	page = s.Refused(s.post("new", s.form("new").With("name", "no spaces", "title", "Kept")), "")
	if !strings.Contains(page, `value="no spaces"`) {
		t.Errorf("the name was lost\n%s", page)
	}

	form := s.form("buckets/docs/settings")
	s.Saved(s.post("buckets/docs/settings", form.With("title", "Help", "maxDocuments", "7", "maxMB", "2")))
	b, err := s.search.Bucket(context.Background(), extkit.Internal, searchv1.Ref{Name: "docs"})
	if err != nil || b.Title != "Help" || b.MaxDocuments != 7 || b.MaxBytes != 2<<20 || b.Description != "Our <b>help</b>" {
		t.Errorf("saved %+v %v", b, err)
	}
	page = s.Refused(s.post("buckets/docs/settings", form.With("title", "Older")), "")
	if !strings.Contains(page, `value="Older"`) {
		t.Errorf("the title was lost\n%s", page)
	}
	page = s.Refused(s.post("buckets/docs/settings", s.form("buckets/docs/settings").With("maxDocuments", "many", "title", "Typed")), "Check the fields")
	if !strings.Contains(page, `value="Typed"`) {
		t.Errorf("the title was lost\n%s", page)
	}

	s.add("docs", "a.md", "apples")
	s.page("buckets/docs/delete", []string{"1 source, 1 document", "be undone"}, nil)
	s.Saved(s.post("buckets/docs/delete", nil))
	s.Page("/_/llm-search/buckets/docs", s.super, 404, nil, nil)
}

func TestSuperdashSources(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	s.add("docs", "a.md", "# Apples\n\nred <b>fruit</b>")
	s.page("buckets/docs", []string{"a.md", "Waiting for an embedding model", "1 source, 1 document, 1 chunk", `data-load="/_/llm-search/notice"`, "/buckets/docs/document?source=a.md"}, []string{"data-busy"})
	s.provider()
	llmsearch.Drain(t, s.App)
	s.page("buckets/docs", []string{"Ready to search", "New version", "/buckets/docs/settings", "/buckets/docs/delete", "/_/llm-search/search?bucket=docs"}, []string{"data-busy", "data-load"})
	s.add("docs", "b.md", "pears")
	s.page("buckets/docs", []string{"data-busy", "Embedding: 0 of 1 chunk"}, nil)
	s.page("buckets/docs/documents", []string{"2 documents", "a.md", "In line", "Ready"}, nil)
	s.page("buckets/docs/documents?source=b.md", []string{"1 document", "b.md"}, []string{">a.md<"})
	s.page("buckets/docs/document?source=a.md&name=a.md", []string{"red &lt;b&gt;fruit&lt;/b&gt;", "<dt>Chunks</dt><dd>1</dd>"}, []string{"<b>fruit", "Open all of it"})
	for _, path := range []string{"buckets/nope", "buckets/docs/documents?source=nope", "buckets/docs/document?source=a.md&name=nope", "buckets/docs/remove?source=nope"} {
		s.Page("/_/llm-search/"+path, s.super, 404, nil, nil)
	}

	s.page("buckets/docs/remove?source=b.md", []string{"b.md", "1 document"}, nil)
	s.Saved(s.post("buckets/docs/remove?source=b.md", nil))
	s.want("docs", "a.md file 1")
}

func TestSuperdashLongLists(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	for i := range 101 {
		if _, err := s.search.Put(context.Background(), extkit.Internal, searchv1.PutInput{Bucket: "docs", Source: "site", Path: fmt.Sprintf("p%03d.md", i), Text: "page"}); err != nil {
			t.Fatal(err)
		}
	}
	s.page("buckets/docs/documents", []string{"101 documents", "p000.md", "p099.md", "?page=2"}, []string{"p100.md"})
	s.page("buckets/docs/documents?page=2", []string{"p100.md"}, []string{"p099.md"})

	s.add("docs", "long.md", strings.Repeat("long text ", 30_000)+"the end")
	s.page("buckets/docs/document?source=long.md&name=long.md", []string{"This is the start of it", "whole=1"}, []string{"the end"})
	res := s.Do("GET", "/_/llm-search/buckets/docs/document?source=long.md&name=long.md&whole=1", nil, s.super)
	to := res.Header.Get("Location")
	if whole := s.Body(s.Do("GET", to, nil, nil)); !strings.HasSuffix(whole, "the end") {
		t.Errorf("%d %s gave %d bytes", res.StatusCode, to, len(whole))
	}
}

func TestSuperdashFiles(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	const add, at = "buckets/docs/add", "/_/llm-search/buckets/docs/add"
	s.Refused(s.post(add, nil), "Choose a file.")
	var zipped bytes.Buffer
	zw := zip.NewWriter(&zipped)
	for _, name := range []string{"one.md", "two.md"} {
		w, _ := zw.Create(name)
		_, _ = io.WriteString(w, "about "+name)
	}
	_ = zw.Close()
	s.Saved(s.Send(at, s.super, s.form(add).Attach("file", "a.md", []byte("apples")).Attach("file", "site.zip", zipped.Bytes())))
	s.want("docs", "a.md file 1, site.zip zip 2")

	// the same name, then the same content under another name
	s.Refused(s.Send(at, s.super, s.form(add).Attach("file", "a.md", []byte("newer"))), "Replace a.md (1 document)?")
	s.Refused(s.Send(at, s.super, s.form(add).Attach("file", "copy.md", []byte("apples"))), "copy.md is the same as a.md")
	s.want("docs", "a.md file 1, site.zip zip 2")
	s.Saved(s.Send(at, s.super, s.form(add).Set("sure", "on").Attach("file", "a.md", []byte("newer")).Attach("file", "copy.md", []byte("newer"))))
	s.want("docs", "a.md file 1, copy.md file 1, site.zip zip 2")
	s.Refused(s.Send(at, s.super, s.form(add).Attach("file", "big.md", bytes.Repeat([]byte("x"), llmsearch.MaxFileBytes+1))), "big.md:")

	// what add.js gets instead of a page
	asks := func(r *http.Request) { s.super(r); r.Header.Set("Accept", "application/json") }
	res := s.Send(at, asks, s.form(add).Attach("file", "again.md", []byte("newer")))
	if body := s.Body(res); res.StatusCode != 409 || !strings.Contains(body, "Add it again anyway?") {
		t.Errorf("%d %s", res.StatusCode, body)
	}
	if q := s.answer("buckets/docs/exists", url.Values{"name": {"a.md"}}, 200)["question"]; !strings.Contains(fmt.Sprint(q), "Replace a.md") {
		t.Errorf("asked %q", q)
	}
	if q := s.answer("buckets/docs/exists", url.Values{"name": {"new.md"}}, 200)["question"]; q != "" {
		t.Errorf("asked %q", q)
	}

	// a new version, under its own name
	const replace = "buckets/docs/replace?source=a.md"
	s.Refused(s.post(replace, nil), "Choose a file.")
	s.Saved(s.Send("/_/llm-search/"+replace, s.super, s.form(replace).Attach("file", "a2.md", []byte("newest"))))
	s.want("docs", "a2.md file 1, copy.md file 1, site.zip zip 2")
	res = s.post("buckets/docs/refresh", url.Values{"source": {"site.zip"}})
	s.Page("/_/llm-search/buckets/docs", superdashtest.After(s.super, res), 200, []string{"Reading site.zip again."}, nil)
}

func TestSuperdashFolder(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	send := func(body string, status int) {
		t.Helper()
		req := httptest.NewRequest("POST", "/_/llm-search/buckets/docs/folder", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		s.super(req)
		rec := httptest.NewRecorder()
		s.Handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
	send(`{"source":"notes","path":"a.md","text":"apples"}`, 200)
	send(`{"source":"notes","path":"2025","text":"1234"}`, 200)
	s.want("docs", "notes folder 2")
	send(`{"source":"notes","keep":["a.md"]}`, 200)
	s.want("docs", "notes folder 1")
	send(`{"source":"notes","path":"","text":"x"}`, 400)
}

func TestSuperdashText(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	const add = "buckets/docs/add/text"
	s.Saved(s.post(add, s.form(add).With("name", "notes.md", "text", "one")))
	page := s.Refused(s.post(add, s.form(add).With("name", "notes.md", "text", "two </textarea>")), "Replace notes.md (1 document)?")
	if !strings.Contains(page, "two &lt;/textarea&gt;") {
		t.Errorf("the text was lost\n%s", page)
	}
	// another name needs its own answer
	s.add("docs", "other.md", "other")
	s.Refused(s.post(add, superdashtest.ReadForm(t, page).With("name", "other.md")), "Replace other.md")
	s.Saved(s.post(add, superdashtest.ReadForm(t, page).With()))
	s.page("buckets/docs/document?source=notes.md&name=notes.md", []string{"two &lt;/textarea&gt;"}, nil)
	s.want("docs", "notes.md text 1, other.md file 1")
}

func TestSuperdashURL(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	const add = "buckets/docs/add/url"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "apples") }))
	defer srv.Close()
	page := srv.URL + "/llms.txt"
	s.Saved(s.post(add, s.form(add).With("url", page, "kind", "page", "every", "week")))
	s.want("docs", page+" page 1")
	s.page("buckets/docs", []string{"Web page · read every week", "read just now", "next check in 7 days"}, []string{"data-busy"})
	src, err := s.App.FindFirstRecordByData(llmsearch.SourcesCollection, "name", page)
	if err != nil {
		t.Fatal(err)
	}
	src.Set("status", llmsearch.SourceReading)
	if err := s.App.Save(src); err != nil {
		t.Fatal(err)
	}
	s.page("buckets/docs", []string{"Reading…", "data-busy", "disabled"}, nil)
	again := s.Refused(s.post(add, s.form(add).With("url", page, "kind", "page", "every", "")), "Replace "+page)
	form := superdashtest.ReadForm(t, again)
	if form.Values.Get("kind") != "page" || form.Values.Get("every") != "" {
		t.Errorf("kept %v", form.Values)
	}
	s.Saved(s.post(add, form.With()))
	s.page("buckets/docs", []string{"read when you refresh it"}, nil)
	kept := s.Refused(s.post(add, s.form(add).With("url", "ftp://example.test", "kind", "page")), "")
	if !strings.Contains(kept, "ftp://example.test") {
		t.Errorf("the address was lost\n%s", kept)
	}
	s.answer("detect", url.Values{"url": {"nonsense"}}, 400)
}

func TestSuperdashCollection(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	posts := core.NewBaseCollection("posts")
	posts.Fields.Add(&core.TextField{Name: "title"}, &core.EditorField{Name: "body"}, &core.EmailField{Name: "contact"},
		&core.TextField{Name: "secret", Hidden: true}, &core.NumberField{Name: "stars"}, &core.BoolField{Name: "published"})
	if err := s.App.Save(posts); err != nil {
		t.Fatal(err)
	}
	s.Add("posts", map[string]any{"title": "Nemo <swims>", "body": "<p>in the sea</p>", "published": true})
	s.Add("posts", map[string]any{"title": "Draft", "body": "not yet"})
	const add = "buckets/docs/add/collection"
	s.page(add, []string{`href="?collection=posts"`}, []string{`collection=_`, `name="field"`})
	s.page(add+"?collection=posts", []string{`value="contact"`}, []string{`value="secret"`, `value="stars"`, `value="id"`})
	if picked := s.form(add + "?collection=posts").Values["field"]; strings.Join(picked, " ") != "title body" {
		t.Errorf("ticked %v", picked)
	}
	none := s.form(add+"?collection=posts").With("filter", "published = true")
	none.Del("field")
	kept := s.Refused(s.post(add+"?collection=posts", none), "Tick at least one field")
	if !strings.Contains(kept, `value="published = true"`) {
		t.Errorf("the filter was lost\n%s", kept)
	}
	kept = s.Refused(s.post(add+"?collection=posts", s.form(add+"?collection=posts").With("filter", "nope = 1")), "")
	if !strings.Contains(kept, `value="nope = 1"`) {
		t.Errorf("the filter was lost\n%s", kept)
	}
	s.Saved(s.post(add+"?collection=posts", s.form(add+"?collection=posts").With("filter", "published = true")))
	llmsearch.Drain(t, s.App)
	s.want("docs", "posts collection 1")
	s.page("buckets/docs", []string{"title, body where published = true"}, nil)
	s.page("buckets/docs/documents", []string{"/document?source=posts"}, []string{"Draft"})
	s.page(add+"?collection=posts", []string{"already follows posts"}, nil)
}

func TestSuperdashSearch(t *testing.T) {
	s := newSite(t)
	s.provider()
	s.bucket("docs")
	s.bucket("blog")
	s.add("docs", "fish.md", "# Fish\n\nNemo swims <b>fast</b>")
	s.add("blog", "birds.md", "# Birds\n\nNemo flies")
	llmsearch.Drain(t, s.App)
	s.page("search", []string{"Tick none for all of them", "blog"}, []string{"No matches"})
	s.page("search?q=nemo+swims", []string{"Nemo swims &lt;b&gt;fast&lt;/b&gt;", "Nemo flies", "Best matches first, by meaning (fake/", "line 3<", "/buckets/docs/document?source=fish.md"}, []string{"<b>fast"})
	s.page("search?q=nemo&bucket=docs", []string{"Nemo swims", `value="docs" checked`}, []string{"Nemo flies"})
	s.page("search?draw=1&bucket=blog", []string{"picked at random", "Nemo flies"}, []string{"Nemo swims"})
}

func TestSuperdashModel(t *testing.T) {
	s := newSite(t)
	s.page("model", []string{"There are no embedding models to choose from yet"}, []string{"Change to"})
	s.provider()
	s.bucket("docs")
	s.add("docs", "a.md", "apples")
	llmsearch.Drain(t, s.App)
	status := func() string {
		st, err := s.search.Status(context.Background(), extkit.Internal)
		if err != nil {
			t.Fatal(err)
		}
		return st.Model
	}
	before, to := status(), "fake/text-embedding-3-large"
	if before == to {
		to = "fake/text-embedding-3-small"
	}
	s.page("model", []string{"Every bucket is embedded with <code>" + before, "The 1 chunk is embedded", to}, nil)
	s.page("model/change?to="+url.QueryEscape(to), []string{"Embed 1 chunk again with <code>" + to, "may charge"}, nil)
	if status() != before {
		t.Error("opening the page changed the model")
	}
	s.Refused(s.post("model/change", url.Values{"to": {"nope"}}), "")
	change := "model/change?to=" + url.QueryEscape(to)
	s.Saved(s.post(change, s.form(change).With())) // sent to its own address, as a browser does
	if status() != to {
		t.Errorf("model %s, want %s", status(), to)
	}
	s.page("model", []string{"Embedding: 0 of 1 chunk (0%)", "data-busy"}, nil)
}

func TestSuperdashChat(t *testing.T) {
	s := newSite(t)
	s.page("chat", []string{"There are no text models to choose from yet"}, []string{"<textarea"})
	s.provider()
	s.bucket("docs")
	s.add("docs", "fish.md", "Nemo swims <b>fast</b>")
	llmsearch.Drain(t, s.App)

	s.Refused(s.post("chat", s.form("chat").With("question", " ")), "Write a question.")
	res := s.post("chat", s.form("chat").With("question", "Who is <u>Nemo</u>?", "model", "fake/chat-2"))
	page := s.Body(res)
	for _, has := range []string{"Who is &lt;u&gt;Nemo&lt;/u&gt;?", "<strong>Nemo</strong> &lt;i&gt;swims&lt;/i&gt; [1]", "From 1 passage", "Nemo swims &lt;b&gt;fast&lt;/b&gt;"} {
		if !strings.Contains(page, has) {
			t.Errorf("no %q in\n%s", has, page)
		}
	}
	if s.cloud.chat["model"] != "chat-2" {
		t.Errorf("asked %v", s.cloud.chat["model"])
	}

	if again := superdashtest.ReadForm(t, s.Body(s.Do("GET", "/_/llm-search/chat", nil, superdashtest.After(s.super, res)))); again.Values.Get("model") != "fake/chat-2" {
		t.Errorf("the next conversation starts with %s", again.Values.Get("model"))
	}

	// a follow-up carries the conversation, streamed as chat.js asks for it
	stream := s.Body(s.post("answer", superdashtest.ReadForm(t, page).With("question", "Is it fast?")))
	if !strings.Contains(stream, "event: text") || !strings.Contains(stream, "event: done") || !strings.Contains(stream, "From 1 passage") {
		t.Errorf("streamed %s", stream)
	}
	sent, _ := json.Marshal(s.cloud.chat["messages"])
	if !strings.Contains(string(sent), "Who is") || !strings.Contains(string(sent), "Is it fast?") {
		t.Errorf("sent %s", sent)
	}

	s.cloud.down = true
	failed := s.Refused(s.post("chat", superdashtest.ReadForm(t, page).With("question", "Still there?")), "Still there?")
	if !strings.Contains(failed, "Who is &lt;u&gt;Nemo") {
		t.Errorf("the conversation was lost\n%s", failed)
	}
}

func TestSuperdashSuperusersOnly(t *testing.T) {
	s := newSite(t)
	s.bucket("docs")
	user := s.SignedIn(devusers.UserEmail)
	for _, path := range []string{"", "new", "search", "chat", "model", "notice", "buckets/docs", "buckets/docs/documents", "model/change", "buckets/docs/settings", "buckets/docs/add", "buckets/docs/add/url", "buckets/docs/add/text", "buckets/docs/add/collection"} {
		s.Page("/_/llm-search/"+path, user, 404, nil, []string{"docs"})
	}
	for _, path := range []string{"buckets/docs/delete", "answer", "detect", "buckets/docs/folder", "buckets/docs/exists"} {
		if res := s.Do("POST", "/_/llm-search/"+path, url.Values{}, user); res.StatusCode != 404 {
			t.Errorf("%s: %d", path, res.StatusCode)
		}
	}
	for _, path := range []string{"documents?bucket=docs", "document?bucket=docs"} {
		if res := s.Do("GET", "/api/_ext/llm-search/"+path, nil, nil); res.StatusCode != 401 && res.StatusCode != 403 {
			t.Errorf("%s: %d", path, res.StatusCode)
		}
	}
	s.want("docs", "")
}
