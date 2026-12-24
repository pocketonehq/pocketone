#!/bin/bash
# Rebuilds the kept modules (example/<folder>/<name>.pb.wasm) from their sources, each in its language's container from
# the Dockerfile beside this script, so any machine gives the same bytes. Needs Docker.
#
#   example/toolchains/build.sh              all of them
#   example/toolchains/build.sh csv qrcode   these folders of example/
#   CHECK=1 example/toolchains/build.sh      builds and compares, without changing the kept files
set -euo pipefail
cd "$(dirname "$0")/.."

modules="summary/go crypto summary/rust summary/zig summary/c summary/llvm summary/wat summary/tinygo
	summary/assemblyscript stats-tinygo edifact-orders-rust order-xml waflows devil markdown sanitize-html qrcode
	thumbnail diff csv"
wrong=0
for dir in ${@:-$modules}; do
	kept=$(ls "$dir"/*.pb.wasm)
	out=$(mktemp -d)
	extra=()
	case "$dir" in
	summary/zig) stage=zig; run='zig build -Doptimize=ReleaseSmall --cache-dir /tmp/zig-local --prefix /tmp/zig-out && cp /tmp/zig-out/bin/*.wasm /out/module.wasm' ;;
	summary/c) stage=zig; run='zig cc -target wasm32-wasi -std=c23 -Os -s -Wl,-z,stack-size=1048576 -o /out/module.wasm main.c' ;;
	summary/llvm) stage=zig; run='zig cc -target wasm32-wasi -Os -s -Wl,-z,stack-size=1048576 -o /out/module.wasm summary.ll' ;;
	summary/wat) stage=wabt; run='wat2wasm summary.wat -o /out/module.wasm' ;;
	summary/tinygo | stats-tinygo) stage=tinygo; run='tinygo build -target=wasip1 -opt=z -no-debug -scheduler=none -o /out/module.wasm .' ;;
	summary/assemblyscript) # the source is mounted read-only: build a copy, with the image's pinned packages
		stage=assemblyscript
		run='cp -r /src /tmp/b && cd /tmp/b && rm -rf node_modules && ln -s /opt/as/node_modules node_modules && npx asc assembly/index.ts --target release --outFile /out/module.wasm' ;;
	summary/go | crypto) stage=go; run='go build -o /out/module.wasm .' ;; # the image sets GOOS, GOARCH and -trimpath
	*) # Rust; the crates' paths are remapped, so the module holds no path of the container
		stage=rust
		extra=(-v pocketone-wasm-cargo:/usr/local/cargo/registry -e CARGO_TARGET_DIR=/tmp/target
			-e "CARGO_ENCODED_RUSTFLAGS=--remap-path-prefix=/usr/local/cargo/registry/src=/cargo")
		run='cargo build --release --locked --target wasm32-wasip1 && cp /tmp/target/wasm32-wasip1/release/*.wasm /out/module.wasm' ;;
	esac
	echo "$dir: building in $stage"
	docker build -q --target "$stage" -t "pocketone-wasm-$stage" toolchains
	docker run --rm -v "$PWD/$dir:/src:ro" -v "$out:/out" -w /src ${extra[@]+"${extra[@]}"} --entrypoint sh "pocketone-wasm-$stage" -c "$run"
	if [ -n "${CHECK:-}" ]; then
		cmp "$out/module.wasm" "$kept" || { echo "$kept isn't what its source builds"; wrong=1; }
	else
		cp "$out/module.wasm" "$kept"
	fi
	rm -r "$out"
done
exit $wrong
