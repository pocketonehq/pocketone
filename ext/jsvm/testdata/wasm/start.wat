(module
  (import "env" "hi" (func $hi (param i32)))
  (func $s (call $hi (i32.const 5)))
  (start $s)
)
