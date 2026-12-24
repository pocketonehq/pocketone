package jsvm

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fetchServer(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Method", r.Method)
		w.Header().Set("X-Type", r.Header.Get("Content-Type"))
		w.Header().Set("X-Length", fmt.Sprint(r.ContentLength))
		w.Header().Add("Set-Cookie", "a=1")
		w.Header().Add("Set-Cookie", "b=2")
		w.Write(b)
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		for i := range 5 {
			fmt.Fprintf(w, "data: %d\n\n", i)
			w.(http.Flusher).Flush()
			select {
			case <-time.After(20 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/gzip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		io.WriteString(z, "unpacked "+r.Header.Get("Accept-Encoding"))
		z.Close()
	})
	mux.HandleFunc("/go", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/echo", http.StatusFound) })
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// fetch against a real server: bodies both ways, streams, forms, redirects, aborts and failures.
func TestFetch(t *testing.T) {
	s := fetchServer(t)
	vm, lines := nodeVM(t, t.TempDir())
	runFinished(t, vm, `const base = "`+s.URL+`"
	globalThis.__finished = (async () => {
		let r = await fetch(base + "/echo", { method: "POST", body: JSON.stringify({ a: 1 }), headers: { "content-type": "application/json" } })
		__print([r.status, r.statusText, r.ok, r.headers.get("x-type"), r.headers.getSetCookie(), r.url === base + "/echo"].join(" "))
		__print(JSON.stringify(await r.json()))
		const f = new FormData(); f.append("a", "1"); f.append("f", new Blob(["hello"], { type: "text/plain" }), "x.txt")
		r = await fetch(base + "/echo", { method: "POST", body: f })
		const back = await new Response(await r.arrayBuffer(), { headers: { "content-type": r.headers.get("x-type") } }).formData()
		__print(r.headers.get("x-length") > 0 && back.get("a") + back.get("f").name + await back.get("f").text())
		r = await fetch(base + "/slow")
		let out = ""
		for await (const c of r.body.pipeThrough(new TextDecoderStream())) out += c.replaceAll("\n", "|")
		__print(out)
		r = await fetch(base + "/echo", { method: "POST", duplex: "half", body: new ReadableStream({ start(c) { c.enqueue(new Uint8Array([65, 66])); c.enqueue(new Uint8Array([67])); c.close() } }) })
		__print(await r.text() + r.headers.get("x-length"))
		const ac = new AbortController()
		r = await fetch(base + "/slow", { signal: ac.signal })
		const reader = r.body.getReader(); await reader.read(); ac.abort()
		try { for (;;) if ((await reader.read()).done) break; __print("done?") } catch (e) { __print(e.name) }
		try { await fetch(base + "/slow", { signal: AbortSignal.timeout(1) }) .then((r) => r.text()) } catch (e) { __print(e.name) }
		try { await fetch("http://127.0.0.1:1/") } catch (e) { __print(e + " " + (e.cause ? "cause" : "")) }
		__print(await (await fetch(base + "/gzip")).text())
		r = await fetch(base + "/go", { method: "POST", body: "gone" })
		__print([r.redirected, r.url === base + "/echo", r.headers.get("x-method"), JSON.stringify(await r.text())].join(" "))
		r = await fetch(base + "/go", { redirect: "manual" })
		__print([r.status, r.headers.get("location")].join(" "))
		try { await fetch(base + "/go", { redirect: "error" }) } catch (e) { __print(e.name) }
		r = await fetch(base + "/status")
		__print([r.status, r.body, await r.text() === ""].join(" "))
		r = await fetch(new Request(base + "/echo", { method: "PUT", body: new URLSearchParams({ q: "é &" }) }))
		const copy = r.clone()
		__print([r.headers.get("x-type"), await r.text(), await copy.text(), r.bodyUsed].join(" "))
		try { await r.text() } catch (e) { __print(e.name) }
		try { await fetch("file:///etc/passwd") } catch (e) { __print(e.name) }
		try { await fetch(base, { signal: AbortSignal.abort() }) } catch (e) { __print(e.name) }
	})()`)
	want := []string{
		"200 OK true application/json a=1,b=2 true", `{"a":1}`, "1x.txthello",
		"data: 0||data: 1||data: 2||data: 3||data: 4||", "ABC-1", "AbortError", "TimeoutError", "TypeError: fetch failed cause",
		"unpacked gzip", `true true GET ""`, "302 /echo", "TypeError", "204  true",
		"application/x-www-form-urlencoded;charset=UTF-8 q=%C3%A9+%26 q=%C3%A9+%26 true", "TypeError", "TypeError", "AbortError",
	}
	if got := strings.Join(*lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

// A body the app doesn't read lets go of its connection, and one that stops coming ends with the client's timeout.
func TestFetchStalled(t *testing.T) {
	stop := make(chan struct{})
	gone := make(chan struct{}, 2)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "start")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			gone <- struct{}{}
		case <-stop:
		}
	}))
	defer s.Close()
	defer close(stop)
	vm, lines := nodeVM(t, t.TempDir())
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const r = await fetch("`+s.URL+`"), reader = r.body.getReader()
		__print(new TextDecoder().decode((await reader.read()).value))
		await reader.cancel()
	})()`)
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Error("cancelling the body left the connection open")
	}
	if len(*lines) != 1 || (*lines)[0] != "start" {
		t.Errorf("got %q", *lines)
	}
}
