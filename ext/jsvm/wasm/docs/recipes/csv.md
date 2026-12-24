---
title: CSV import
description: Import records from a CSV file, quoted fields and all, with the csv crate.
---

# CSV import

## What it's for

Customers, products, price lists: the data people already have is in a spreadsheet, and the easiest way out of one is
CSV. Splitting lines on commas works until a field holds a comma, a quote or a line break, which real files do. The
module reads CSV properly with the [csv](https://crates.io/crates/csv) crate (quotes, `""` inside quotes, CRLF line
ends, Excel's UTF-8 BOM) and gives back one JSON object per row, keyed by the header line.

## The route

An API route a superuser posts a file to, which imports it into `contacts` (`name` text, required; `email` email):

```ts
// pb_pages/import/contacts.ts: superusers import contacts from a CSV file (the request body)
interface CsvImport {
  rows: Array<{ name: string; email: string }> // one object per row, keyed by the header line
  errors: Array<{ line: number; message: string }>
}

const { run } = require(__hooks + "/lib/wasm")

export async function post(ctx: any) {
  if (!ctx.auth?.isSuperuser()) throw ctx.httpError(403, "Superusers only")
  const csv = new Uint8Array(toBytes(ctx.req.event.request.body))
  const { rows, errors }: CsvImport = JSON.parse(run("csv", csv))
  const contacts = ctx.app.findCollectionByNameOrId("contacts")
  ctx.app.runInTransaction((txApp: any) => {
    for (const row of rows) {
      const contact = new Record(contacts)
      contact.load({ name: row.name, email: row.email })
      txApp.save(contact) // an invalid row throws: nothing is imported
    }
  })
  return ctx.res.json({ imported: rows.length, skipped: errors })
}
```

```sh
curl -H "Authorization: $TOKEN" --data-binary @contacts.csv http://127.0.0.1:8090/import/contacts
```

`run` is the [helper](../index.md#a-helper-for-your-app) these docs use. The file is the request body, sent as it is; `ctx.req.event` is PocketBase's request event, and its `request.body` is the raw body. In a transaction, the import is all or nothing: a row the collection
refuses (a blank `name`, a bad email) stops it with that row's error, and nothing is saved. A row with the wrong
number of fields doesn't stop it; it's skipped and listed with its line number:

```json
{"imported": 2, "skipped": [{"line": 4, "message": "CSV error: record 3 (line: 4, byte: 64): found record with 1 fields, but the previous record has 2 fields"}]}
```

## The module

[`src/main.rs`](../../example/csv/src/main.rs):

```rust
let mut reader = csv::ReaderBuilder::new().delimiter(delimiter).from_reader(data);
for result in reader.records() {
    match result {
        Ok(record) => { /* one object: column name -> value */ }
        Err(e) => { /* {line, message} into errors */ }
    }
}
```

`run` reads comma-separated files, `tsv` tab-separated and `semicolon` semicolon-separated, which is what spreadsheets
save in many European locales: `run("csv", csv, "semicolon")`. Every value comes back as a string, as it
is in the file; convert numbers and dates in your page code, or let the collection's field types do it.

## Build

```sh
cd ext/jsvm/wasm/example/csv
cargo build --release --target wasm32-wasip1   # rustup target add wasm32-wasip1 first
cp target/wasm32-wasip1/release/csv.wasm pb_hooks/csv.pb.wasm
```

## Cost

108 KB. The first call compiles it (about 40 ms); later calls read a small file in about 0.3 ms.

## Limits

- The file, the module's copy of it and the rows that come back are all in your app's memory (64 MB by default), and the
  rows repeat the column names. Split a file of more than a few MB.
- Spreadsheet formulas come through as their saved values, if the file has them; CSV has no types or formatting.
