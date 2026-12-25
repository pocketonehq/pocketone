;; A library, the shape wasm-pack makes: it imports from the JS file beside it, and has a run of its own.
(module
  (import "./lib_bg.js" "twice" (func $twice (param i32) (result i32)))
  (func (export "run") (param i32) (result i32) (i32.add (call $twice (local.get 0)) (i32.const 1)))
)
