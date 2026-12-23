---
title: Choosing a language
description: Which languages build WASM modules for your app, what each one costs per call, and how to pick.
---

# Choosing a language

A module is a plain WASI program, so any language that builds one works. The program reads its input on stdin, writes its output on stdout, and gets the function it was asked for as its first argument (`run` unless your code says otherwise). It fails by exiting non-zero with a JSON error on stderr. [Writing a module](../../README.md#writing-a-module) has the whole contract; each page here shows it in one language, with a module you can build and page code that calls it.

## What each language costs

A module's first call compiles it, which takes time in step with its size. Then the module stays loaded, and later calls start its program right away. After a restart, or 5 minutes with no calls, the next call loads the machine code from a cache on disk, about 20 times faster than compiling ([How a module loads](../index.md#how-a-module-loads)). Measured on a laptop (an M1 Max, 2026-12-23) with the summary example in each language, one call at a time. Each measure has its own log scale, so the small bars stay visible; the numbers give the real gaps (Go's first call takes about 160 times as long as WAT's).

<figure class="bar-chart">
<figcaption><span class="bar-key size">Module size</span><span class="bar-key first">First call</span><span class="bar-key later">Later calls</span></figcaption>
<div class="bar-group"><span>LLVM IR</span><div>
<div class="bar-line"><span class="bar size" style="--w: 12%"></span><span>3.8 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 7%"></span><span>8 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 27%"></span><span>0.08 ms</span></div>
</div></div>
<div class="bar-group"><span>WAT</span><div>
<div class="bar-line"><span class="bar size" style="--w: 4%"></span><span>1.8 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 4%"></span><span>7 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 4%"></span><span>0.02 ms</span></div>
</div></div>
<div class="bar-group"><span>AssemblyScript</span><div>
<div class="bar-line"><span class="bar size" style="--w: 22%"></span><span>10 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 13%"></span><span>12 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 11%"></span><span>0.03 ms</span></div>
</div></div>
<div class="bar-group"><span>C</span><div>
<div class="bar-line"><span class="bar size" style="--w: 31%"></span><span>25 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 22%"></span><span>21 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 43%"></span><span>0.2 ms</span></div>
</div></div>
<div class="bar-group"><span>Zig</span><div>
<div class="bar-line"><span class="bar size" style="--w: 45%"></span><span>95 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 30%"></span><span>36 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 33%"></span><span>0.11 ms</span></div>
</div></div>
<div class="bar-group"><span>Rust</span><div>
<div class="bar-line"><span class="bar size" style="--w: 46%"></span><span>98 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 30%"></span><span>35 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 16%"></span><span>0.04 ms</span></div>
</div></div>
<div class="bar-group"><span>TinyGo</span><div>
<div class="bar-line"><span class="bar size" style="--w: 57%"></span><span>284 KB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 43%"></span><span>80 ms</span></div>
<div class="bar-line"><span class="bar later" style="--w: 25%"></span><span>0.07 ms</span></div>
</div></div>
<div class="bar-group"><span>Go</span><div>
<div class="bar-line"><span class="bar size" style="--w: 85%"></span><span>4.3 MB</span></div>
<div class="bar-line"><span class="bar first" style="--w: 85%"></span><span>1.1 s</span></div>
<div class="bar-line"><span class="bar later" style="--w: 85%"></span><span>2.4 ms</span></div>
</div></div>
</figure>

WAT and LLVM IR are written by hand in assembly languages, for fun: they show how small a module can get when nothing comes along that the program doesn't use. Each language's page ([C](c.md), [AssemblyScript](assemblyscript.md), [Rust](rust.md), [Zig](zig.md), [TinyGo](tinygo.md), [Go](go.md), [WAT](wat.md), [LLVM IR](llvm.md)) links its summary example. A bigger program (a library that parses XML, a crate that resizes images) takes longer in every language, about in step with its size. A module's machine code stays in memory while it's loaded: under 1 MB for C, Rust, Zig or TinyGo, 18 MB for Go.

## How to pick

- **On a hot path** (every record save, every request): C, Rust, Zig or AssemblyScript. TinyGo if you'd rather write Go.
- **Off the hot path** (a cron job, an import, an admin action): any of them, Go included. Go's 2.4 ms per call and 18 MB while it's loaded are fine there, and its standard library is all there.
- **For a library that only exists in one language:** that language. Rust has the most libraries that build for WASI as they are; C libraries that only compute (parsers, codecs, compression) build with `zig cc`.
- **Many calls at once:** smaller modules run more at once. With the defaults, 8 calls of a Rust or Zig module run side by side, but only 2 of a Go one (`MaxModulesMB`, in [Configure](../../README.md#configure)).

## What runs

Modules run in [wazero](https://wazero.io), which runs WebAssembly 2.0 (SIMD, bulk memory, multi-value and reference types included) and WASI preview 1. Building for these targets works:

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

These don't run, and fail when the module loads, with a message that says why:

- **WASI preview 2 and components** (Rust's `wasm32-wasip2`, `cargo component`, `componentize-py`): a component isn't a preview 1 program.
- **Languages that need WebAssembly GC or exception handling** (Kotlin/Wasm, Dart, Java through WasmGC, C++ with exceptions on).
- **Modules that import anything but WASI**, such as an Extism plugin or a module built for the browser (`wasm32-unknown-unknown`, wasm-bindgen).

[Other languages](others.md) covers the rest.
