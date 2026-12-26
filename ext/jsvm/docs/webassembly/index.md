---
title: WebAssembly
description: "Run code written in Go, Rust, C or Zig from your hooks and pages, for libraries JavaScript doesn't have and work JavaScript does too slowly."
---

# WebAssembly

Your hooks and page code have the same `WebAssembly` as browsers and Node. Use it for a library that only exists in Rust, Go or C, or for work (parsing, image processing, crypto, number crunching) that's too slow in JS.

There are two ways to meet a WebAssembly module:

- **An npm package that has one inside,** such as `sql.js`, `hash-wasm`, `yoga-layout` or `@resvg/resvg-wasm`. Install it and import it like any other package.
- **A program you or someone else compiled for WASI,** the system interface that most languages build for. It reads its input and prints its answer, and `node:wasi` runs it. The rest of this page is about these.

## Run a program

The Markdown program from the [recipes](recipes/markdown.md) is kept built in the repository. In your app's folder:

```bash
curl -L -o pb_hooks/markdown.pb.wasm \
  https://github.com/pocketonehq/pocketone/raw/main/ext/jsvm/wasm/example/markdown/markdown.pb.wasm
```

Import it, and call `run` with its input:

```ts
// pb_hooks/notes.pb.ts
import { run } from "./markdown.pb.wasm"

onRecordCreate((e) => {
  e.record.set("html", run(e.record.getString("body")))
  e.next()
}, "notes")
```

`run` gives the program your text on its stdin and returns what it prints. Each call has new, empty memory, and the program sees nothing but its input. A WASI program's file gives you:

- **`run(input, fn)`**: text in, text out. The input can also be bytes (a `Uint8Array`).
- **`runJSON(input, fn)`**: the same with JSON both ways. Pass an object, get an object back.
- **`module`**: the compiled program, for [options of your own](#more-control).

`fn` is the program's first argument, for a program that does more than one thing. It's `"run"` when you leave it out. When the program exits with an error, both throw an `Error` with its `status`, `stdout` and `stderr`.

In a page, load it with `require`. `__hooks` is the path of your `pb_hooks` folder, which a page needs because its own relative paths can't leave `pb_pages`:

```ts
// pb_pages/notes.ts
const markdown = require(__hooks + "/markdown.pb.wasm")

export async function post(ctx: any) {
  const { body } = ctx.req.body()
  const note = new Record(ctx.app.findCollectionByNameOrId("notes"))
  note.load({ body, html: markdown.run(body) })
  ctx.app.save(note)
  return ctx.res.json(201, { id: note.id, html: note.getString("html") })
}
```

A program only your pages use can go in `pb_pages/_private/` instead: `require("markdown.pb.wasm")` finds it there by name.

This program passes raw HTML through, so for text your users write, add [Sanitize HTML](recipes/sanitize-html.md) after it.

## Libraries

A `.wasm` file that isn't a WASI program gives you its own functions, as in Node: `import { add } from "./add.wasm"`. They take and return numbers, so most libraries come as an npm package whose JS passes text and objects for you. Packages made with `wasm-pack` load their `.wasm` file this way.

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
const hello = require(__hooks + "/hello.pb.wasm")

export async function get(ctx: any) {
  return ctx.res.json(hello.runJSON({ name: ctx.params.name }))
}
```

```bash
curl localhost:8090/hello/pocket
# {"greeting":"Hello, POCKET!"}
```

## More control

`WASI.run` runs a program with options of your own:

```ts
import { WASI } from "node:wasi"
import { module as convert } from "./convert.pb.wasm"

const { status, stdout, stderr } = WASI.run(convert, {
  args: ["convert", "/in/a.csv"],         // the program's name, then its arguments
  env: { LANG: "en" },
  input: "a,b",                           // what it reads from stdin: text or bytes
  preopens: { "/in": `${__hooks}/data` }, // folders it can use, by the name it sees
  encoding: "utf8",                       // stdout and stderr as text; without it they're Buffers
})
```

It works like Node's `spawnSync`: it gives the program's exit status and what it wrote. PocketOne adds it to Node's `WASI` class, which has everything else in [Node's docs](https://nodejs.org/api/wasi.html).

## What a program can reach

It gets the input, arguments and environment variables you pass, and nothing else: no database, network or other programs. It has no files either, unless you name folders in `preopens`. It then reads and writes in those folders only; `..` and links don't lead out of them.

A program that crashes throws a `WebAssembly.RuntimeError` your code can catch, and the app goes on. What it printed before that is on the error's `stdout` and `stderr`.

## Time and memory

- **A module compiles once.** Loading a program for the first time takes 13 to 140 ms for the C, Rust and Zig programs here and about 1.2 s for a Go one. The machine code is saved in `pb_cache/wasm`, so after a restart it loads in a few milliseconds (Go: 42 ms).
- **It runs where it's called.** Other requests wait while a program runs, and it stops at the app's [time limit](../index.md#6-memory-and-time-limits) if there is one (5 seconds on a multisite host). The programs on these pages take a few milliseconds; put longer work in a [worker](../workers.md#run-a-webassembly-program-in-a-worker).
- **Every run starts fresh.** The program gets new, empty memory. When it needs to remember something, your code keeps it and passes it in: see [Keeping state in JS](state.md).
- **Its memory counts toward your app's.** Where the app has a memory limit, a module may be up to a quarter of it in size (16 MB on a multisite host), and what it allocates comes out of the same limit. On 32-bit ARM, a module's memory can grow to 256 MB at most, and less when several modules are loaded, unless it starts larger.
- **Build without WebAssembly exceptions.** A module that uses them doesn't compile. With Emscripten that means leaving out `-fwasm-exceptions`; `-fexceptions` works.
- **Compiling has limits.** It may take 30 seconds, and one function may have 10,000 blocks, loops and `if`s. SQLite's largest has under 900.
- **Modules deploy with your app** when they're in `pb_hooks/`.

## When to use it

Most code should stay in JS: reading and saving records, checking input, building a response, and JSON, which PocketOne handles in Go. Passing data to a program and back takes time as well, so give it one big job per request rather than many small ones.

If you build your own binary, plain Go is faster still and can use the database, but nothing limits its time or memory.

## Next

- **[Choosing a language](languages/index.md):** C and C++, Go, TinyGo, Rust, Zig, AssemblyScript, and what else runs.
- **[Recipes](recipes/index.md):** programs built on real libraries, each with page code that calls it.
- **[Keeping state in JS](state.md):** programs that work on a series, with the state held by your app.
