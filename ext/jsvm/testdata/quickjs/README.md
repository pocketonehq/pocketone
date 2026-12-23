QuickJS's own language tests, unchanged, from the release our engine is built from (`modernc.org/libquickjs` v0.13.1 is
[bellard/quickjs](https://github.com/bellard/quickjs) `3d5e064`, `tests/`). `quickjs_test.go` runs them. When libquickjs
is updated, copy them again from the commit its `builder.json` names. The rest of `tests/` needs the `qjs` program's own
`std` and `os` modules, which our engine doesn't have.
