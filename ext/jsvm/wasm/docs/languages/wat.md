---
title: WebAssembly text (WAT)
description: Write a WASM module for your app by hand in WebAssembly's own text format, calling WASI directly, with no compiler and no libc.
---

# WebAssembly text (WAT)

WAT is WebAssembly's assembly language: the instructions a module is made of, written as text. Writing a module in it means no compiler, no runtime and no libc, only the module and the WASI functions it imports. The summary example is 1.8 KB, the smallest module here: its first call compiles it in about 13 ms, and later calls take 0.25 ms.

It's for fun and for learning what's under every other page here. For real work, any other language is less code: the summary takes about 200 lines of WAT.

## Set up

```bash
brew install wabt   # wat2wasm, wasm2wat, and friends
```

## The module

[`example/summary/wat`](../../example/summary/wat/summary.wat) takes a text on stdin, like the [C](c.md) one, and prints `{"text", "words"}`. It does by hand what libc and a compiler do for the other languages:

- **It imports WASI directly:** `args_sizes_get` and `args_get` for the function asked for, `fd_read` for stdin, `fd_write` for stdout and stderr, `proc_exit` to fail.
- **It lays out its own memory:** fixed addresses for its strings, the arguments, and the input from 64 KB up, growing memory with `memory.grow` as the input needs it.
- **It exports `_start`**, the function a WASI program runs.

```wat
(module
  (import "wasi_snapshot_preview1" "fd_read" (func $fd_read (param i32 i32 i32 i32) (result i32)))
  (import "wasi_snapshot_preview1" "fd_write" (func $fd_write (param i32 i32 i32 i32) (result i32)))
  (import "wasi_snapshot_preview1" "proc_exit" (func $proc_exit (param i32)))
  ;; ...
  (memory (export "memory") 2)
  (data (i32.const 160) "{\22code\22:\22no_such_function\22,\22message\22:\22only run\22}")

  ;; end the program with an error your code can read from stderr
  (func $fail (param $ptr i32) (param $len i32)
    (call $write (i32.const 2) (local.get $ptr) (local.get $len))
    (call $proc_exit (i32.const 1)))

  ;; space, tab, newline, vertical tab, form feed, carriage return
  (func $space (param $c i32) (result i32)
    (i32.or (i32.eq (local.get $c) (i32.const 32))
            (i32.lt_u (i32.sub (local.get $c) (i32.const 9)) (i32.const 5))))

  (func $main (export "_start")
    ;; read argv[1], read stdin, count the words,
    ;; write {"text": ..., "words": ...}
  ))
```

## Build

```bash
wat2wasm summary.wat -o pb_hooks/summary.pb.wasm
```

`wasm2wat` turns any module back into text, which is a good way to see what a compiler made: `wasm2wat pb_hooks/summary.pb.wasm | less`.

## Call it

With the [helper](../index.md#a-helper-for-your-app) these docs use:

```ts
const { body } = ctx.req.body()
const { run } = require(__hooks + "/lib/wasm")
const out: { text: string; words: number } = JSON.parse(run("summary", String(body ?? "")))
```

## What to know

- **A trap is a crash.** An out-of-bounds load, a division by zero or `unreachable` throws a `WebAssembly.RuntimeError`. The example uses `unreachable` when memory can't grow.
- **What runs** is WebAssembly 2.0 with tail calls and exception handling. GC and threads fail when the module compiles.
