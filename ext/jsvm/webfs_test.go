package jsvm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func storageVM(t *testing.T) (*VM, *[]string, string) {
	t.Helper()
	dir := t.TempDir()
	vm, lines := nodeVM(t, dir)
	vm.StorageDir = filepath.Join(dir, "opfs")
	return vm, lines, dir
}

const failsWith = `const fails = async (f) => { try { await f(); return "worked" } catch (e) { return String(e?.name) } };`

func TestWebFileSystem(t *testing.T) {
	vm, lines, dir := storageVM(t)
	runFinished(t, vm, `globalThis.__finished = (async () => { `+failsWith+`
		const p = (...a) => __print(a.map((x) => typeof x === "string" ? x : JSON.stringify(x)).join(" "))
		const root = await navigator.storage.getDirectory()
		p(root.kind, root.name === "", root instanceof FileSystemDirectoryHandle, String(root))
		p(await fails(() => root.getFileHandle("a.txt")), await fails(() => root.getDirectoryHandle("d")))
		const docs = await root.getDirectoryHandle("docs", { create: true })
		const a = await docs.getFileHandle("a.json", { create: true })
		p((await a.getFile()).size)
		const w = await a.createWritable()
		await w.write("hello")
		await w.write({ type: "write", position: 1, data: new Uint8Array([69]) })
		await w.write(new Blob([" wor", "ld"]))
		await w.seek(0); await w.write(new Uint8Array([72]).buffer)
		p("before close:", (await a.getFile()).size)
		await w.close()
		const f = await a.getFile()
		p(await f.text(), f.name, f.type, f.size, f instanceof File, Math.abs(Date.now() - f.lastModified) < 60000)
		const keep = await a.createWritable({ keepExistingData: true })
		await keep.truncate(4); await keep.write({ type: "write", data: "!" }); await keep.close()
		p(await (await a.getFile()).text())
		p("old snapshot:", await fails(() => f.text()))
		const s = await (await a.getFile()).slice(1, 3).text()
		p(s)
		// a stream piped into a file
		await new Blob(["piped"]).stream().pipeTo(await (await docs.getFileHandle("b", { create: true })).createWritable())
		p(await new Response(await (await docs.getFileHandle("b")).getFile()).text())
		const names = []
		for await (const [name, h] of docs) names.push(name + ":" + h.kind)
		for await (const k of docs.keys()) names.push(k)
		for await (const h of root.values()) names.push(h.name)
		p(names)
		p(await root.resolve(a), await docs.resolve(root), await root.resolve(root), await a.isSameEntry(await docs.getFileHandle("a.json")), await a.isSameEntry(docs))
		p(await fails(() => docs.getDirectoryHandle("b")), await fails(() => root.getFileHandle("docs")), await fails(() => root.removeEntry("docs")), await fails(() => root.removeEntry("nope")))
		for (const n of ["", ".", "..", "a/b", "a\\b", "/etc"]) p(await fails(() => root.getFileHandle(n, { create: true })))
		const open = await a.createWritable()
		p("open:", await fails(() => docs.removeEntry("a.json")), await fails(() => root.removeEntry("docs", { recursive: true })))
		await open.write("lost"); await open.abort()
		p(await (await a.getFile()).text(), await fails(() => open.write("x")))
		const bad = await a.createWritable()
		p(await fails(() => bad.write({ type: "seek" })), await fails(() => bad.close()))
		const h2 = structuredClone({ a, f: await a.getFile() })
		p(await (await h2.a.getFile()).text(), await h2.f.text(), h2.f.name)
		await root.removeEntry("docs", { recursive: true })
		p(await fails(() => a.getFile()), await fails(() => docs.getFileHandle("x", { create: true })))
		p(typeof a.createSyncAccessHandle, await navigator.storage.persist(), await fails(() => new FileSystemFileHandle()))
	})()`)
	want := `directory true true [object FileSystemDirectoryHandle]
NotFoundError NotFoundError
0
before close: 0
HE world a.json application/json 8 true true
!E w
old snapshot: NotReadableError
E 
piped
["a.json:file","b:file","a.json","b","docs"]
["docs","a.json"] null [] true false
TypeMismatchError TypeMismatchError InvalidModificationError NotFoundError
TypeError
TypeError
TypeError
TypeError
TypeError
TypeError
open: NoModificationAllowedError NoModificationAllowedError
!E w undefined
SyntaxError TypeError
!E w !E w a.json
NotFoundError NotFoundError
undefined true TypeError`
	if got := strings.Join(*lines, "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "opfs", "tmp")); len(left) != 0 {
		t.Errorf("left over: %v", left)
	}
}

// In a worker, files also open for blocking reads and writes, once at a time; the end of the worker frees them.
func TestWebFileSystemInWorkers(t *testing.T) {
	vm, lines, dir := storageVM(t)
	writeFiles(t, dir, map[string]string{"w.mjs": failsWith + `
		self.onmessage = async ({ data: file }) => {
			const h = await file.createSyncAccessHandle()
			const out = [h.write(new TextEncoder().encode("0123456789")), h.write(new Uint8Array([65, 66]), { at: 12 }), h.getSize()]
			const b = new Uint8Array(20)
			out.push(h.read(b, { at: 8 }), [...b.subarray(0, 7)].join(), h.read(b))
			h.truncate(3); h.flush()
			out.push(h.getSize(), await fails(() => file.createSyncAccessHandle()), await fails(() => file.createWritable()))
			h.close(); h.close()
			out.push(await fails(() => h.getSize()))
			const shared = [await file.createSyncAccessHandle({ mode: "read-only" }), await file.createSyncAccessHandle({ mode: "read-only" })]
			out.push(await fails(() => file.createSyncAccessHandle()), await fails(() => shared[0].write(b)))
			postMessage(out)
		}`})
	runFinished(t, vm, `globalThis.__finished = (async () => { `+failsWith+`
		const root = await navigator.storage.getDirectory()
		const file = await root.getFileHandle("db", { create: true })
		const w = new Worker("w.mjs")
		const out = await new Promise((resolve, reject) => { w.onmessage = (e) => resolve(e.data); w.onerror = (e) => reject(e.error); w.postMessage(file) })
		__print(out.join(" "))
		__print(await fails(() => root.removeEntry("db")))
		w.terminate()
		for (let i = 0; i < 100 && await fails(() => root.removeEntry("db")) !== "worked"; i++) await new Promise((r) => setTimeout(r, 20))
		__print(await fails(() => root.getFileHandle("db")))
	})()`)
	want := `10 2 14 6 56,57,0,0,65,66,0 0 3 NoModificationAllowedError NoModificationAllowedError InvalidStateError NoModificationAllowedError NoModificationAllowedError|NoModificationAllowedError|NotFoundError`
	if got := strings.Join(*lines, "|"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestNoStorageFolder(t *testing.T) {
	vm, lines := nodeVM(t, t.TempDir())
	runFinished(t, vm, `globalThis.__finished = navigator.storage.getDirectory().catch((e) => __print(e.name))`)
	if got := strings.Join(*lines, "|"); got != "SecurityError" {
		t.Error(got)
	}
}

// SQLite's own WebAssembly build keeps a database in the web's file system, from one worker to the next.
func TestSQLiteInWebFileSystem(t *testing.T) {
	dir := npmDir(t)
	writeFiles(t, dir, map[string]string{"db.mjs": `
		import { readFileSync } from "node:fs"
		// "exports" gives Node the build without the file system, so this names the other
		import init from "./node_modules/@sqlite.org/sqlite-wasm/dist/index.mjs"
		const wasm = new WebAssembly.Module(readFileSync(new URL(import.meta.resolve("@sqlite.org/sqlite-wasm/sqlite3.wasm"))))
		self.onmessage = async () => {
			const sqlite3 = await init({ instantiateWasm: (imports, done) => done(new WebAssembly.Instance(wasm, imports)) })
			const pool = await sqlite3.installOpfsSAHPoolVfs({})
			const db = new pool.OpfsSAHPoolDb("/app.db")
			db.exec("create table if not exists t (a); insert into t values ('x'), ('é')")
			postMessage(JSON.stringify(db.exec("select count(*), max(a) from t", { returnValue: "resultRows" })))
		}`})
	vm, lines := nodeVM(t, dir)
	vm.StorageDir = filepath.Join(t.TempDir(), "opfs")
	runFinished(t, vm, `globalThis.__finished = (async () => {
		for (let i = 0; i < 2; i++) {
			const w = new Worker("db.mjs")
			__print(await new Promise((resolve, reject) => { w.onmessage = (e) => resolve(e.data); w.onerror = (e) => reject(e.error); w.postMessage(1) }))
			w.terminate()
			await new Promise((r) => setTimeout(r, 200))
		}
	})()`)
	if got := strings.Join(*lines, "|"); got != `[[2,"é"]]|[[4,"é"]]` {
		t.Error(got)
	}
}
