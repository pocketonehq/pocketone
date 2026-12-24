---
title: Image thumbnails
description: Make a PNG thumbnail of an uploaded photo in page code, with the image crate.
---

# Image thumbnails

## What it's for

A gallery, a product list or a profile page shows many images small. Sending each one full size is slow on a phone.
PocketBase can make thumbnails of a file field on request (`?thumb=100x100`); a module lets you make your own when the
file is uploaded: a fixed size, a PNG whatever came in, kept in its own field you can query and send anywhere. The
module uses the [image](https://crates.io/crates/image) crate, built with PNG and JPEG only.

## The route

A `photos` collection with two file fields, `image` (what the user uploads) and `thumb`. An API route takes the
upload (a multipart form with an `image` field) and saves the photo with its thumbnail:

```ts
// pb_pages/photos.ts: an uploaded photo is saved with a 256 px PNG thumbnail in its thumb field
const { run } = require(__hooks + "/lib/wasm")

export async function post(ctx: any) {
  if (!ctx.auth) throw ctx.httpError(401, "Sign in to upload")
  const [file] = ctx.req.files("image")
  if (!file) throw ctx.httpError(400, "No image")
  const reader = file.reader.open()
  let bytes: Uint8Array
  try {
    bytes = new Uint8Array(toBytes(reader))
  } finally {
    reader.close()
  }
  const thumb: { width: number; height: number; png: string } = JSON.parse(run("thumbnail", bytes))
  const photo = new Record(ctx.app.findCollectionByNameOrId("photos"))
  photo.set("image", file)
  photo.set("thumb", $filesystem.fileFromBytes(Array.from(Buffer.from(thumb.png, "base64")), "thumb.png"))
  ctx.app.save(photo)
  return ctx.res.json(201, { id: photo.id })
}
```

`run` is the [helper](../index.md#a-helper-for-your-app) these docs use. `ctx.req.files` gives the files uploaded with this request, ready for a record field. A `Uint8Array` goes to the module
as it is. The module answers with JSON, `{width, height, png}`, the PNG as base64; `$filesystem.fileFromBytes`
takes the bytes as a plain array, hence `Array.from`.

## The module

[`src/main.rs`](../../example/thumbnail/src/main.rs) reads the image, scales it to fit, and writes a PNG:

```rust
let size = match std::env::args().nth(1).as_deref() {
    Some("run") => 256,
    Some("small") => 64,
    // ...
};
let img = image::load_from_memory(&input)
    .unwrap_or_else(|e| fail("bad_image", &format!("not a PNG or JPEG image: {e}")));
let thumb = if img.width() > size || img.height() > size { img.thumbnail(size, size) } else { img };
```

`run` fits the image in 256×256 and `small` in 64×64, kept in proportion (`run("thumbnail", bytes, "small")` for the
small one). It also takes the image as base64 text.

## Build

```sh
cd ext/jsvm/wasm/example/thumbnail
cargo build --release --target wasm32-wasip1   # rustup target add wasm32-wasip1 first
cp target/wasm32-wasip1/release/thumbnail.wasm pb_hooks/thumbnail.pb.wasm
```

## Cost

448 KB. The first call compiles it (about 130 ms). Decoding is most of a later call: a 1280×853 JPEG takes about 70 ms, a
1920×1280 one about 140 ms, a 2560×1706 one about 250 ms (2026-12-23, a laptop).

## Limits

- The decoded image has to fit in your app's memory with everything else, 64 MB by default: it takes 3 bytes a pixel,
  so 4000×2666 is 32 MB. An image that doesn't fit throws; raise the
  [memory limit](/docs/quickjs#6-memory-and-time-limits) for big camera photos.
- Other requests wait while it decodes. For photos that take more than a few milliseconds, run it
  [in a worker](../index.md#long-work-goes-in-a-worker).
- PNG and JPEG only. WebP, GIF and others are one Cargo feature each on the `image` crate, and make the module bigger.
