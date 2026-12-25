package jsvm

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// The embedded types.d.ts declares every hook of this repo's core: a core hook added without `go generate` fails here.
func TestTypesCoverCoreHooks(t *testing.T) {
	appType := reflect.TypeOf(struct{ core.App }{})
	for i := 0; i < appType.NumMethod(); i++ {
		m := appType.Method(i)
		if !strings.HasPrefix(m.Name, "On") || m.Name == "OnServe" {
			continue
		}
		decl := "declare function " + jsName(m.Name) + "("
		if !strings.Contains(string(typesFile), decl) {
			t.Errorf("types.d.ts has no %q: run go generate in ext/jsvm", decl)
		}
	}
}

// types.d.ts ends with the current pocketone.d.ts: an edit to it without `go generate` fails here.
func TestTypesIncludePocketOne(t *testing.T) {
	src, err := os.ReadFile("pocketone.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(typesFile), string(src)) {
		t.Fatal("types.d.ts doesn't end with pocketone.d.ts: run go generate in ext/jsvm")
	}
}

type typerExt struct{ decl string }

func (x typerExt) TypeScript() string { return x.decl }

// types.d.ts is the engine's declarations plus every extension's (js.Typer).
func TestTypesFileWithExtensions(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	dir := t.TempDir()
	ext := typerExt{"declare var $demo: { ping(): string };"}
	if err := Register(app, Config{HooksDir: filepath.Join(dir, "pb_hooks"), TypesDir: dir, Extensions: []any{ext}}); err != nil {
		t.Fatal(err)
	}
	if err := app.Bootstrap(); err != nil { // the file is written after bootstrap
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "types.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), string(typesFile)) || !strings.Contains(string(got), ext.decl) {
		t.Fatal("types.d.ts should be the engine's declarations followed by the extension's")
	}
}

// tsc type-checks hooks written for this engine against the declarations: ES module and CommonJS hooks, .async,
// top-level await, require, Buffer, process, import.meta, a PocketOne core hook and an extension's global. Skipped
// when tsc isn't installed.
func TestTypesCheckWithTSC(t *testing.T) {
	ext := typerExt{"declare var $demo: { ping(): string; work(ctx: context.Context, n: number): string; any(v: any, n: number): number };"}
	files := map[string]string{
		"pb_hooks/lib/store.ts": `
			export const state = { hits: 0 }
			export const bump = (): number => ++state.hits
		`,
		"pb_hooks/main.pb.ts": `
			import { bump } from "./lib/store.ts"
			const posts = await $app.findCollectionByNameOrId.async("posts")
			await sleep.async(10)
			routerAdd("GET", "/hello/{id}", async (e) => {
				const rec = await $app.findRecordById.async("posts", e.request!.pathValue("id"))
				const title: string = rec.getString("title")
				return e.json(200, { title, n: bump(), url: import.meta.url, col: posts.name, demo: $demo.ping() })
			})
			onFilesystemCreate((e) => { e.next() })
			// an event's embedded request event is a member of it, beside the fields it promotes
			onFileDownloadRequest((e) => {
				const re: core.RequestEvent = e.requestEvent
				re.response.header().set("X-Name", e.servedName)
				e.response.header().set("X-Path", e.requestEvent.request!.url!.path)
				e.next()
			})
			onRecordAfterCreateError((e) => { const type: string = e.recordEvent.type; console.log(type); e.next() })
			// a context.Context first parameter is the engine's to pass; a context JS passes bounds the call
			const stop = new CancelContext()
			const ctx = new TimeoutContext(5, stop)
			const w: string = await $demo.work.async(5)
			const w2: string = await $demo.work.async(ctx, 5)
			const w3: string = await $demo.work.async(new Context(), 5)
			const n: number = await $demo.any.async("x", 1) // a first parameter typed any is still passed
			stop.cancel("done")
			ctx.cancel()
			$app.withContext(ctx)
			console.log(w, w2, w3, n)
		`,
		"pb_hooks/legacy.pb.cts": `
			const lib = require("./lib/legacy.cjs")
			const b64: string = Buffer.from("hi").toString("base64")
			const home: string | undefined = process.env.HOME
			console.log(lib, b64, home)
			onRecordCreate((e) => { e.next() }, "posts")
		`,
		"pb_migrations/1700000000_init.ts": `
			migrate((app) => {
				app.save(new Collection({ name: "notes", type: "base" }))
			})
		`,
	}
	files["pb_hooks/std.pb.ts"] = `
		import fs, { readFileSync, type Stats } from "node:fs"
		import * as fsp from "fs/promises"
		import path from "path"
		import EventEmitter from "node:events"
		import assert from "assert"
		import { createHash, pbkdf2Sync, scrypt, timingSafeEqual } from "crypto"
		import { URL as NodeURL } from "url"
		import { Buffer as B } from "node:buffer"
		import util from "util"
		const text: string = readFileSync("a.txt", "utf8")
		const bytes: Buffer = await fsp.readFile("a.txt")
		const st: Stats = fs.statSync(path.join("a", "b"))
		fs.readdir(".", { withFileTypes: true }, (err, list) => console.log(list[0].isFile()))
		const names: string[] = fs.readdirSync(".")
		class Bus extends EventEmitter { hi(): boolean { return this.emit("hi", 1) } }
		new Bus().on("hi", (n) => console.log(n)).hi()
		assert(st.size > 0)
		fs.cpSync("a", "b", { recursive: true, filter: (from) => from !== "x" })
		await fsp.cp("a", "b", { filter: async () => true })
		scrypt("p", "s", 32, { N: 1024 }, (err, key) => console.log(key.toString("hex")))
		const derived: Buffer = pbkdf2Sync("p", "s", 1000, 32, "sha256")
		console.log(derived)
		assert.deepStrictEqual(names, [])
		const hex: string = createHash("sha256").update(text).digest("hex")
		const same: boolean = timingSafeEqual(bytes, B.from(hex, "hex"))
		const u: URL = new URL("/x?a=1", "https://example.com")
		const a: string | null = u.searchParams.get("a")
		for (const [k, v] of new NodeURL(u).searchParams) console.log(k, v)
		const copy: { d: Date } = structuredClone({ d: new Date() })
		const id: string = crypto.randomUUID()
		new EventTarget().dispatchEvent(new Event("x"))
		console.log(same, a, copy, id, util.inspect(u), new TextDecoder("latin1").decode(new TextEncoder().encode(btoa("a"))), performance.now(), bytes.readUInt16BE(0))
	`
	files["pb_hooks/web.pb.ts"] = `
		import { Readable, Transform, PassThrough } from "node:stream"
		import Stream from "stream"
		import { pipeline } from "stream/promises"
		import { text as textOf } from "stream/consumers"
		import { createGzip, gunzipSync, constants } from "zlib"
		import { createReadStream, createWriteStream, openAsBlob } from "fs"
		import { open } from "fs/promises"
		import http, { type IncomingMessage } from "http"
		import * as https from "node:https"
		import { WASI } from "node:wasi"
		import { run, runJSON, module as program } from "./markdown.pb.wasm"
		import { createRequire } from "module"
		import { createCipheriv, createDecipheriv, generateKeyPairSync, createSign, createPublicKey, sign, verify, createHash, createECDH } from "crypto"

		const res: Response = await fetch(new Request("https://example.com", { headers: { a: "b" } }), { signal: AbortSignal.timeout(5000) })
		if (!res.ok) throw new Error(res.statusText)
		for await (const piece of res.body!.pipeThrough(new DecompressionStream("gzip")).pipeThrough(new TextDecoderStream())) piece.toUpperCase()
		const form = new FormData()
		form.append("file", new File(["a", new Uint8Array(2), new Blob()], "a.txt", { type: "text/plain" }))
		form.set("n", 1)
		await fetch("https://example.com", { method: "POST", body: form })
		await fetch("https://example.com", { method: "POST", body: ReadableStream.from(["a"]), duplex: "half" })
		const own: ReadableStream<number> = new ReadableStream({ start(c) { c.enqueue(1); c.close() } })
		const { done, value } = await own.getReader().read()
		console.log(done, value, Response.json({ a: 1 }).headers.get("content-type"))

		await pipeline(createReadStream("a"), createGzip({ level: 9 }), createWriteStream("a.gz"))
		await pipeline([1, 2], async function* (source: AsyncIterable<number>) { for await (const n of source) yield n + 1 }, new PassThrough({ objectMode: true }), { signal: new AbortController().signal })
		class Upper extends Transform { _transform(b: Buffer, _: BufferEncoding, done: (e: null, out: string) => void) { done(null, b.toString().toUpperCase()) } }
		const all: string = await textOf(Readable.from(["a"]).pipe(new Upper()))
		const isStream: boolean = new PassThrough() instanceof Stream
		const list: any[] = await Readable.from([1]).map((n) => n * 2).toArray()
		console.log(all, isStream, list, gunzipSync("x").toString(), constants.Z_BEST_SPEED, (await openAsBlob("a")).size)
		const f = await open("a", "r+")
		const { bytesRead, buffer } = await f.read(Buffer.alloc(4), 0, 4, 0)
		await f.close()

		http.get("http://example.com", (r: IncomingMessage) => { r.setEncoding("utf8").on("data", (s) => console.log(s, r.statusCode)) }).on("error", console.error)
		const q = https.request({ hostname: "example.com", method: "PUT", agent: new https.Agent({ keepAlive: true }) })
		q.setHeader("a", "b")
		q.end("body")
		const ws = new WebSocket("wss://example.com", { protocols: ["a"], headers: { cookie: "x" } })
		ws.onmessage = (e) => ws.send(e.data)
		ws.addEventListener("close", (e: CloseEvent) => console.log(e.code))

		const c = createCipheriv("aes-256-gcm", Buffer.alloc(32), Buffer.alloc(12))
		const sealed: Buffer = Buffer.concat([c.update("x", "utf8"), c.final()])
		const hexed: string = c.update("x", "utf8", "hex") + c.final("hex")
		createDecipheriv("aes-256-gcm", Buffer.alloc(32), Buffer.alloc(12)).setAuthTag(c.getAuthTag())
		const { publicKey, privateKey } = generateKeyPairSync("rsa", { modulusLength: 2048 })
		const good: boolean = verify("sha256", sealed, publicKey, sign("sha256", sealed, { key: privateKey, padding: 6 }))
		const signature: string = createSign("RSA-SHA256").update("x").sign(privateKey, "base64url")
		createReadStream("a").pipe(createHash("sha256"))
		const key = await crypto.subtle.importKey("raw", sealed, { name: "HMAC", hash: "SHA-256" }, false, ["sign"])
		const mac: ArrayBuffer = await crypto.subtle.sign("HMAC", key, sealed)
		console.log(bytesRead, buffer.length, hexed, good, signature, createPublicKey(privateKey).asymmetricKeyType, mac.byteLength, createECDH("prime256v1").generateKeys("hex"))

		const { instance } = await WebAssembly.instantiate(sealed, { env: { memory: new WebAssembly.Memory({ initial: 1 }) } })
		const out: string = WASI.run(new WebAssembly.Module(sealed), { args: ["a"], input: "x", encoding: "utf8" }).stdout
		const raw: Buffer = WASI.run(new WebAssembly.Module(sealed)).stdout
		const html: string = run("# Hello") + run(sealed, "small")
		const report: { count: number } = runJSON({ values: [1] }, "add")
		WASI.run(program, { input: html })
		console.log(report.count, instance.exports.add(1, 2), out, raw, createRequire(import.meta.url)("x"), import.meta.resolve("x"))

		const worker = new Worker(new URL("./lib/w.mjs", import.meta.url), { type: "module", name: "w" })
		worker.onmessage = (e: MessageEvent<{ n: number }>) => console.log(e.data.n)
		worker.onerror = (e) => console.log(e.message)
		const { port1, port2 } = new MessageChannel()
		worker.postMessage({ port2 }, [port2])
		port1.onmessage = (e) => { console.log(e.data); worker.terminate() }

		const root = await navigator.storage.getDirectory()
		const file = await (await root.getDirectoryHandle("d", { create: true })).getFileHandle("f", { create: true })
		const w = await file.createWritable({ keepExistingData: true })
		await w.write({ type: "write", position: 2, data: "x" })
		await new Response("y").body!.pipeTo(w)
		for await (const [name, handle] of root) if (handle.kind === "file") console.log(name, (await handle.getFile()).lastModified)
	`
	files["pb_hooks/lib/w.ts"] = `
		onmessage = async (e) => {
			const root = await navigator.storage.getDirectory()
			const a = await (await root.getFileHandle("db", { create: true })).createSyncAccessHandle()
			postMessage(a.write(new Uint8Array(e.data), { at: a.getSize() }))
			a.close()
			close()
		}
	`
	out, err := runTSC(t, ext, files)
	if err != nil {
		t.Fatalf("tsc: %v\n%s", err, out)
	}

	// .async drops only a context.Context: the other arguments are still checked
	files["pb_hooks/wrong.pb.ts"] = `
		const s: string = await $demo.work.async("five")
	`
	out, err = runTSC(t, ext, files)
	if err == nil || !strings.Contains(out, "wrong.pb.ts") {
		t.Fatalf("tsc should reject a string for a number after the context:\n%s", out)
	}

	// .async is typed, not any: its promise isn't a Record
	files["pb_hooks/wrong.pb.ts"] = `
		const r: core.Record = $app.findRecordById.async("posts", "x")
	`
	out, err = runTSC(t, ext, files)
	if err == nil || !strings.Contains(out, "Promise<") {
		t.Fatalf("tsc should reject a Promise used as a Record:\n%s", out)
	}
}

func runTSC(t *testing.T, ext typerExt, files map[string]string) (string, error) {
	t.Helper()
	tsc, err := exec.LookPath("tsc")
	if err != nil {
		t.Skip("tsc isn't installed")
	}
	dir := t.TempDir()
	p := &plugin{config: Config{Extensions: []any{ext}, TypesDir: dir,
		HooksDir: filepath.Join(dir, "pb_hooks"), MigrationsDir: filepath.Join(dir, "pb_migrations")}}
	all := map[string]string{
		"types.d.ts": string(p.typesContent()),
		// the tsconfig.json the engine writes (skipLibCheck: PocketBase's generated declarations have two type
		// errors of their own)
		"tsconfig.json": string(p.tsconfigContent()),
	}
	for k, v := range files {
		all[k] = v
	}
	writeFiles(t, dir, all)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tsc, "-p", dir)
	b, err := cmd.CombinedOutput()
	return string(b), err
}
