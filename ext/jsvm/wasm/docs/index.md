---
title: WebAssembly
description: "Run code written in Go, Rust, C or Zig from your page code with the standard WebAssembly API and node:wasi, for libraries JavaScript doesn't have and work JavaScript does too slowly."
path: /docs/wasm
section: Server code
nav: WebAssembly
---

# WebAssembly

Your page code and hooks have the same `WebAssembly` as browsers and Node. Use it for a library that only exists in Rust, Go or C, or for work (parsing, image processing, crypto, number crunching) that's too slow in JS.

There are two ways to meet a WebAssembly module:

- **An npm package that has one inside,** such as `sql.js`, `hash-wasm`, `yoga-layout` or `@resvg/resvg-wasm`. Install it and import it like any other package.
- **A program you or someone else compiled for WASI,** the system interface that most languages build for. It reads its input and prints its answer, and `node:wasi` runs it. The rest of this page is about these.

## Run a program

The Markdown program from the [recipes](recipes/markdown.md) is kept built in the repository. In your app's folder:

```bash
curl -L -o pb_hooks/markdown.pb.wasm \
  https://github.com/pocketonehq/pocketone/raw/main/ext/jsvm/wasm/example/markdown/markdown.pb.wasm
```

Compile it once, then run it with `WASI.run`:

```ts
import { readFileSync } from "node:fs"
import { WASI } from "node:wasi"

const markdown = new WebAssembly.Module(readFileSync(`${__hooks}/markdown.pb.wasm`))

const { status, stdout, stderr } = WASI.run(markdown, {
  args: ["markdown", "run"], // the program's name, then its arguments
  input: "# Hello",          // what it reads from stdin: text or bytes
  encoding: "utf8",          // stdout and stderr as text; without it they're Buffers
})
// stdout is "<h1>Hello</h1>\n"
```

`WASI.run` works like Node's `spawnSync`: it gives the program's exit status and what it wrote. PocketOne adds it to Node's `WASI` class, which has everything else in [Node's docs](https://nodejs.org/api/wasi.html).

## A helper for your app

The examples in these docs call programs through one small file. Add it to your app and change it as you like:

```ts
// pb_hooks/lib/wasm.ts: runs the WASI programs in pb_hooks, pb_hooks/<name>.pb.wasm
import { readFileSync } from "node:fs"
import { WASI } from "node:wasi"

const modules = new Map<string, WebAssembly.Module>()

/** Runs a program with input on its stdin, and gives what it prints. fn is its first argument. */
export function run(name: string, input: string | Uint8Array, fn = "run"): string {
  let module = modules.get(name)
  if (!module) {
    module = new WebAssembly.Module(readFileSync(`${__hooks}/${name}.pb.wasm`))
    modules.set(name, module)
  }
  const { status, stdout, stderr } = WASI.run(module, { args: [name, fn], input, encoding: "utf8" })
  if (status !== 0) throw new Error(`${name}: ${stderr}`)
  return stdout
}

/** The same with JSON both ways. */
export function runJSON(name: string, input: unknown, fn = "run"): any {
  return JSON.parse(run(name, JSON.stringify(input), fn))
}
```

In a hook, `import { run } from "./lib/wasm"`. In a page:

```ts
// pb_pages/notes.ts
const { run } = require(__hooks + "/lib/wasm")

export async function post(ctx: any) {
  const { body } = ctx.req.body()
  const note = new Record(ctx.app.findCollectionByNameOrId("notes"))
  note.load({ body, html: run("markdown", body) })
  ctx.app.save(note)
  return ctx.res.json(201, { id: note.id, html: note.getString("html") })
}
```

This program passes raw HTML through, so for text your users write, add [Sanitize HTML](recipes/sanitize-html.md) after it.

## Write your first program

It's an ordinary command-line program. Here's one in Go:

```go
// main.go
package main

import (
	"encoding/json"
	"os"
	"strings"
)

func main() {
	var in struct {
		Name string `json:"name"`
	}
	json.NewDecoder(os.Stdin).Decode(&in)
	if in.Name == "" {
		os.Stderr.WriteString("say who to greet")
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(map[string]string{
		"greeting": "Hello, " + strings.ToUpper(in.Name) + "!",
	})
}
```

Build it into your `pb_hooks/`. Go can build WebAssembly with nothing extra; [TinyGo](languages/tinygo.md) makes the same program 15 times smaller:

```bash
GOOS=wasip1 GOARCH=wasm go build -o pb_hooks/hello.pb.wasm .                    # Go: 4.3 MB
tinygo build -target=wasip1 -opt=z -no-debug -scheduler=none -o pb_hooks/hello.pb.wasm .   # TinyGo: 284 KB
```

```ts
// pb_pages/hello/[name].ts
const { runJSON } = require(__hooks + "/lib/wasm")

export async function get(ctx: any) {
  return ctx.res.json(runJSON("hello", { name: ctx.params.name }))
}
```

```bash
curl localhost:8090/hello/pocket
# {"greeting":"Hello, POCKET!"}
```

## Long work goes in a worker

WebAssembly runs where it's called. While a program runs, the app's other hooks and pages wait, and the app's [time limit](/docs/quickjs#6-memory-and-time-limits) stops it, 5 seconds by default. That's fine for the programs on these pages, which take a few milliseconds. For longer work, such as large images, call it from a [`Worker`](/docs/quickjs#workers), which runs beside the rest of your app and may compute for up to 15 minutes:

```ts
// pb_hooks/lib/wasm-worker.ts
import { runJSON } from "./wasm"
self.onmessage = (e) => postMessage(runJSON(e.data.name, e.data.input))
```

```ts
// pb_pages/report.ts
export async function post(ctx: any) {
  const worker = new Worker(`${__hooks}/lib/wasm-worker.ts`)
  const report = await new Promise((resolve, reject) => {
    worker.onmessage = (e) => resolve(e.data)
    worker.onerror = (e) => reject(e.error)
    worker.postMessage({ name: "report", input: ctx.req.body() })
  })
  return ctx.res.json(report)
}
```

The worker ends with the request.

## What a program can reach

It gets the input, arguments and environment variables you pass, and nothing else: no database, network or other programs. It has no files either, unless you name folders in `preopens`:

```ts
WASI.run(convert, { args: ["convert", "/in/a.csv"], preopens: { "/in": `${__hooks}/data` } })
```

It then reads and writes in that folder only; `..` and links don't lead out of it.

A program that crashes throws a `WebAssembly.RuntimeError` your code can catch, and the app goes on. What it printed before that is on the error's `stdout` and `stderr`.

## Compiling and memory

- **A module compiles once.** The first `new WebAssembly.Module(bytes)` takes 13 to 140 ms for the C, Rust and Zig programs here and about 1.2 s for a Go one. The machine code is saved in `pb_cache/wasm`, so after a restart it loads in a few milliseconds (Go: 42 ms). Keep the module in a variable, as the helper does.
- **Every run starts fresh.** `WASI.run` gives the program new, empty memory. When it needs to remember something, your code keeps it and passes it in: see [Keeping state in JS](guides/state.md).
- **Its memory counts toward your app's.** A module may be up to a quarter of the app's memory limit in size (16 MB of the default 64), and what it allocates comes out of the same limit.
- **Build without WebAssembly exceptions.** A module that uses them doesn't compile. With Emscripten that means leaving out `-fwasm-exceptions`; `-fexceptions` works.
- **Compiling has limits.** It may take 30 seconds, and one function may have 10,000 blocks, loops and `if`s. SQLite's largest has under 900.
- **Modules deploy with your app** when they're in `pb_hooks/`.

## When to use it

Most code should stay in JS: reading and saving records, checking input, building a response, and JSON, which PocketOne handles in Go. Passing data to a program and back takes time as well, so give it one big job per request rather than many small ones.

If you build your own binary, plain Go is faster still and can use the database, but nothing limits its time or memory.

## Next

- **[Choosing a language](languages/index.md):** C and C++, Go, TinyGo, Rust, Zig, AssemblyScript, and what else runs.
- **[Recipes](recipes/index.md):** programs built on real libraries, each with page code that calls it.
- **[Keeping state in JS](guides/state.md):** programs that work on a series, with the state held by your app.
