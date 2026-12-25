---
title: Other languages
description: What another language needs to build a WASM module your app can run, and how the usual candidates fit.
---

# Other languages

Any language works when it builds a **WASI preview 1 program**: a module with a `_start` function that imports nothing but `wasi_snapshot_preview1`, and uses no WebAssembly GC or threads. `new WebAssembly.Module(bytes)` throws for one that does, and says what it needs.

The languages below weren't tried for these docs. What's said of each is what its own tools document.

| Language | Fits? | Notes |
|---|---|---|
| Swift | Yes | The Swift SDK for WASI (`swift build --swift-sdk wasm32-unknown-wasi`) builds WASI preview 1 programs. Foundation makes modules several MB, so it compiles for a long time and every run holds more memory. |
| C# / .NET | Likely too big | .NET's WASI build carries its runtime: tens of MB, over the 16 MB an app with the default memory limit can compile. |
| Nim, Odin, D | Through C or LLVM | Each can target `wasm32-wasi`, through C (`zig cc`) or its own LLVM backend. |
| Grain, MoonBit | Check the target | Both build WebAssembly; a module runs here only if their WASI output is preview 1 with no other imports. |
| Kotlin/Wasm, Dart, Java (WasmGC) | No | They need WebAssembly GC. |
| Python, Ruby, JavaScript | Not as interpreters | An interpreter built for WASI (CPython, Ruby, QuickJS) needs its standard library as files (`preopens`) and tens of MB. A tool that bundles the script and interpreter into one preview 1 program (Javy's static mode for JavaScript) can work, at a few MB per module. For JS, your page code is already JavaScript. |

To check a module without an app, run it with the [wazero CLI](https://wazero.io), which runs it with the same engine:

```bash
echo '{"text":"hi"}' | wazero run mymodule.wasm run
```

Then copy it to `pb_hooks/<name>.pb.wasm`.
