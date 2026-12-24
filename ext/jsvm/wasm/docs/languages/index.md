---
title: Choosing a language
description: Which languages build WASM modules for your app, what each one costs per call, and how to pick.
---

# Choosing a language

A program built for WASI works whatever it's written in. It reads its input on stdin, writes its output on stdout, and exits with a status, 0 when it worked. The examples take the function they're asked for as their first argument, and fail with a JSON error on stderr; that's a habit of these docs, not a rule. Each page here shows one language, with a program you can build and page code that calls it.

## What each language costs

A module compiles once, in step with its size, and its machine code is saved: after a restart it loads from there. Then each run starts the program in new memory. Measured on a laptop (an M1 Max, 2026-12-23) with the summary example in each language:

| Language | Module | Compiling, once | Loading after a restart | A run |
|---|---|---|---|---|
| [WAT](wat.md) | 1.8 KB | 13 ms | 0.2 ms | 0.25 ms |
| [LLVM IR](llvm.md) | 3.8 KB | 15 ms | 0.2 ms | 0.25 ms |
| [AssemblyScript](assemblyscript.md) | 10 KB | 13 ms | 0.3 ms | 0.25 ms |
| [C](c.md) | 25 KB | 20 ms | 1 ms | 0.3 ms |
| [Zig](zig.md) | 95 KB | 37 ms | 1.5 ms | 0.4 ms |
| [Rust](rust.md) | 98 KB | 42 ms | 1.5 ms | 0.3 ms |
| [TinyGo](tinygo.md) | 284 KB | 88 ms | 3.7 ms | 0.3 ms |
| [Go](go.md) | 4.3 MB | 1.2 s | 42 ms | 3 ms |

WAT and LLVM IR are written by hand in assembly languages, for fun: they show how small a module can get when nothing comes along that the program doesn't use. A bigger program (a library that parses XML, a crate that resizes images) takes longer in every language, about in step with its size. A module's machine code stays in memory while it's loaded: under 1 MB for C, Rust, Zig or TinyGo, 18 MB for Go.

## How to pick

- **On a hot path** (every record save, every request): C, Rust, Zig or AssemblyScript. TinyGo if you'd rather write Go.
- **Off the hot path** (a cron job, an import, an admin action): any of them, Go included. Go's 3 ms per run and 18 MB of machine code are fine there, and its standard library is all there.
- **For a library that only exists in one language:** that language. Rust has the most libraries that build for WASI as they are; C libraries that only compute (parsers, codecs, compression) build with `zig cc`.

## What runs

Modules run in [wazero](https://wazero.io), which runs WebAssembly 2.0 (SIMD, bulk memory, multi-value and reference types included), tail calls and exception handling. `node:wasi` gives programs WASI preview 1. Building for these targets works:

| Language | Target |
|---|---|
| C, C++ | `wasm32-wasi` (`zig cc`, or clang with wasi-libc) |
| Rust | `wasm32-wasip1` |
| AssemblyScript | `asc` with `@assemblyscript/wasi-shim` |
| Zig | `wasm32-wasi` |
| TinyGo | `wasip1` |
| Go | `GOOS=wasip1 GOARCH=wasm` |
| WebAssembly text | `wat2wasm` (WABT) |
| LLVM IR | `wasm32-wasi` (`zig cc`, or clang) |

These don't work with `node:wasi`:

- **WASI preview 2 and components** (Rust's `wasm32-wasip2`, `cargo component`, `componentize-py`): a component isn't a preview 1 program.
- **Languages that need WebAssembly GC** (Kotlin/Wasm, Dart, Java through WasmGC), and programs built with threads.

A module that imports something of its own, such as one built for the browser with wasm-bindgen or Emscripten, comes with JavaScript that provides it: use that, or pass the imports to `new WebAssembly.Instance(module, imports)` yourself.

[Other languages](others.md) covers the rest.
