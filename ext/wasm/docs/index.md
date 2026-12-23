---
title: WASM
description: "Bring your own WASM: call code written in Go, Rust, C or Zig from your page code, for libraries JavaScript doesn't have and work JavaScript does too slowly."
path: /docs/wasm
section: Server code
nav: WASM modules
---

# WASM

**Bring your own WASM.** Your page code is TypeScript, and most of the time that's all you need. Sometimes it isn't: the library you need only exists in Rust or Go, or the work (parsing, image processing, crypto, number crunching) is too slow in JS. WASM lets your page code call code written in another language, compiled to WebAssembly, as if it were a JavaScript function:

```ts
const out = await $wasm.run.async<{ greeting: string }>("hello", { name: "pocket" })
// out is { greeting: "Hello, POCKET!" }
```

It's built into `pocketone`. There's nothing to install and nothing to configure: put a module in `pb_hooks/` and call it from your page code.

## How it works

A module is a small program compiled to WebAssembly: a `.pb.wasm` file in `pb_hooks/`. A call works like running a command-line tool:

1. Your code calls `$wasm.run.async(name, input)`.
2. The module starts with empty memory, reads the input, and writes its answer.
3. Your code gets the answer back, parsed from JSON, and carries on.

The module runs in a sealed box. It can't touch your database, your files, the network or other programs; it sees only the input your code gives it, and its answer goes only back to your code. Your code stays in charge: it decides what goes in and what to do with what comes out. A module that crashes, loops or runs out of memory fails its own call, and the app goes on.

## Try it in two minutes

You don't need a compiler to try it. The Markdown module from the [recipes](recipes/markdown.md) is kept built in the repository. In your app's folder:

```bash
curl -L -o pb_hooks/markdown.pb.wasm \
  https://github.com/pocketonehq/pocketone/raw/main/ext/wasm/example/markdown/markdown.pb.wasm
```

Add an API route that saves a note with its Markdown rendered to HTML:

```ts
// pb_pages/notes.ts
export async function post(ctx: any) {
  const { body } = ctx.req.body()
  const note = new Record(ctx.app.findCollectionByNameOrId("notes"))
  note.load({ body, html: await $wasm.run.async<string>("markdown", body) })
  ctx.app.save(note)
  return ctx.res.json(201, { id: note.id, html: note.getString("html") })
}
```

Make a `notes` collection with two text fields, `body` and `html`, then post a note with `# Hello` and some `**bold**` text in its body:

```bash
curl -X POST localhost:8090/notes -H "Content-Type: application/json" -d '{"body":"# Hello\n\nSome **bold** text"}'
```

The saved note's `html` field is the rendered HTML. This module passes raw HTML through, so for text your users write, add [Sanitize HTML](recipes/sanitize-html.md) after it.

## Write your first module

A module is an ordinary program: it reads its input from stdin and prints its answer to stdout. Here's one in Go:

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
		os.Stderr.WriteString(`{"code":"no_name","message":"say who to greet"}`)
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(map[string]string{
		"greeting": "Hello, " + strings.ToUpper(in.Name) + "!",
	})
}
```

Build it into your `pb_hooks/`. Go can build WebAssembly with nothing extra; [TinyGo](languages/tinygo.md) makes the same program 15 times smaller and much faster to call:

```bash
GOOS=wasip1 GOARCH=wasm go build -o pb_hooks/hello.pb.wasm .                    # Go: 4.3 MB
tinygo build -target=wasip1 -opt=z -no-debug -scheduler=none -o pb_hooks/hello.pb.wasm .   # TinyGo: 284 KB
```

Call it from an API route:

```ts
// pb_pages/hello/[name].ts
export async function get(ctx: any) {
  const out = await $wasm.run.async<{ greeting: string }>("hello", { name: ctx.params.name })
  return ctx.res.json(out)
}
```

```bash
curl localhost:8090/hello/pocket
# {"greeting":"Hello, POCKET!"}
```

That's the whole contract:

- **Input:** your code's value arrives on stdin, as JSON (a string or bytes arrive as they are).
- **Output:** what the module prints comes back to your code, parsed if it's JSON.
- **Errors:** to fail, the module exits non-zero. If it prints `{"code", "message"}` to stderr, your code's `catch` gets those as `err.code` and `err.message`.

## Good to know

- **Calls are async.** Use `await $wasm.run.async(...)` in an `async` handler. The module runs off the JS engine, so the rest of your app keeps serving requests while it works.
- **Every call starts fresh.** Nothing carries over from one call to the next, so a module can't remember anything. When it needs to, your code keeps the state and passes it in: see [Keeping state in JS](guides/state.md).
- **The first call compiles the module, later calls don't.** A C, Rust or Zig module takes 20 to 40 ms the first time and 0.2 ms or less after. A Go module takes about a second, then 2.4 ms. [Choosing a language](languages/index.md) compares them, and [How a module loads](#how-a-module-loads) says how long it stays in memory.
- **A call has 5 seconds and 32 MB of memory.** One that goes over fails alone, with an error your code can catch, and the app goes on. [Configure](../README.md#configure) lists the limits and how to change them.
- **Modules deploy with your app.** They live in `pb_hooks/`, so git, `pocketone deploy` and anything else that ships `pb_hooks/` ships them too. Replacing a module's file takes effect on the next call.

## How a module loads

Before a module can run, its WebAssembly is compiled to machine code for your server's CPU. That's the slow part, so PocketOne does it once:

1. **The first call** compiles the module and saves the machine code on disk, in `pb_cache/wasm`.
2. **Later calls** find the module still loaded in memory and start its program right away.
3. **After a restart, or 5 minutes with no calls,** the module is no longer in memory. The next call loads the saved machine code from disk: 1 to 6 ms for a small module, about 45 ms for one built with Go.

Only the machine code is kept. Every call gets new, empty memory and runs the program from its start, so nothing one request sent is there for the next one.

Loaded modules take memory, about 4 times their file size. The files of the loaded modules add up to at most 10 MB (`MaxModulesMB`), so that's about 40 MB of memory at most. When a call needs room for another module, the ones not called for the longest time are unloaded. A module nobody calls is never loaded.

## When to use WASM, JS or Go

Most page code should stay in JS. A module is worth it for two things: a library JS doesn't have, and work that keeps the processor busy, such as loops over numbers, images, compression or crypto.

This is how many requests a second each one answered for three jobs, in the same app on a laptop (an M1 Max, 2026-12-23). The modules are written in Zig. Go is a route in a custom PocketOne build.

| One request at a time | JS | WASM | Go |
|---|---|---|---|
| Count the primes below 60,000 | 15 | 245 | 792 |
| The last six digits of the millionth Fibonacci number | 20 | 198 | 259 |
| Write 2,000 records as JSON and parse them again | 386 | 295 | 542 |

| 50 clients at once | JS | WASM | Go |
|---|---|---|---|
| Count the primes below 60,000 | 16 | 1,540 | 5,094 |
| The last six digits of the millionth Fibonacci number | 20 | 1,372 | 1,660 |
| Write 2,000 records as JSON and parse them again | 447 | 1,416 | 2,091 |

- **JS** for reading and saving records, checking input, building a response, and JSON. `JSON.parse` and `JSON.stringify` are handled by PocketOne in Go, so a module that only works on JSON is slower for a single request. JS runs one piece of code at a time per app, so a long loop also holds up the app's other hooks and pages.
- **WASM** for heavy work and libraries from other languages, when you want to keep running the standard `pocketone`. Calls run beside your JS and beside each other, up to 8 at once, which is why modules pull ahead with many clients, JSON included.
- **Go** when you already build your own binary, or the work needs the database, files or the network. It's the fastest of the three, but nothing limits its time or memory: an endless loop or a leak there affects the whole app, where a module's only fails its own call.

Passing data to a module and back takes time as well: it's written as JSON on one side and parsed on the other. Give a module one big job per request, not many small ones.

## Next

- **[Choosing a language](languages/index.md):** C and C++, Go, TinyGo, Rust, Zig, AssemblyScript, and what else runs.
- **[Recipes](recipes/index.md):** modules built on real libraries, each with page code that calls it: Markdown, HTML sanitizing, thumbnails, QR codes, diffs, CSV.
- **[Keeping state in JS](guides/state.md):** modules that work on a series, with the state held by your app.
- **[Extension reference](../README.md):** every call, error code, limit and setting, and how it works inside.
