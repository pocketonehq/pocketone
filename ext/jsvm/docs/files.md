---
title: Files
description: Read, write, list and clean up files in PocketOne hooks with Node's fs and path modules, or with the web file system.
---

# Files

Node's `fs` reads and writes files on the server. `node:fs/promises` has the versions you `await`:

```ts
// pb_hooks/notes.pb.ts
import { appendFile, mkdir, readFile } from "node:fs/promises"
import path from "node:path"

const dir = path.join($app.dataDir(), "notes") // pb_data/notes

routerAdd("POST", "/notes/{name}", async (e) => {
  const file = path.join(dir, path.basename(e.request.pathValue("name")) + ".txt")
  await mkdir(dir, { recursive: true })
  await appendFile(file, toString(e.request.body) + "\n")
  return e.string(200, await readFile(file, "utf8"))
})
```

```bash
curl -d "buy tea" http://127.0.0.1:8090/notes/today
# buy tea
curl -d "call Sam" http://127.0.0.1:8090/notes/today
# buy tea
# call Sam
```

Files your users upload belong in a file field of a collection, where API rules decide who can read them. Use `fs` for
your app's own files: exports, caches, templates, settings.

## Where files go

Start every path from a folder you know:

- **`$app.dataDir()`** is `pb_data`, for data your app writes. It's in the app's backups, and a deploy leaves it alone.
- **`__hooks`** is `pb_hooks`, for files you ship with your code. A deploy replaces them, so don't write there.
- **`os.tmpdir()`** from `node:os` is for files you need for a moment.

A path like `data/x.txt` starts at the folder the app was started in, which may not be the same on your server.

`path.basename` keeps a name that came from a visitor inside your folder. Without it, `../../secret` could reach a file
you didn't mean to show.

## Read a file once, at the start

The top of a hook file runs when the app starts, so it can use the `Sync` functions. Handlers then have the content at
hand:

```ts
// pb_hooks/plans.pb.ts
import { readFileSync } from "node:fs"

const plans = JSON.parse(readFileSync(`${__hooks}/plans.json`, "utf8"))

routerAdd("GET", "/plans", (e) => e.json(200, plans))
```

```json
// pb_hooks/plans.json
[{ "name": "Free", "price": 0 }, { "name": "Pro", "price": 12 }]
```

```bash
curl http://127.0.0.1:8090/plans
# [{"name":"Free","price":0},{"name":"Pro","price":12}]
```

In a handler, use `node:fs/promises`. `readFileSync` there holds up every other request until it's done.

## Replace a file safely

Write to a new file, then rename it over the old one. Anyone reading gets the old file or the new one, never half of
one:

```ts
// pb_hooks/lib/replace-file.ts
import { rename, writeFile } from "node:fs/promises"

export async function replaceFile(file: string, content: string) {
  const temp = `${file}.${crypto.randomUUID()}.tmp`
  await writeFile(temp, content)
  await rename(temp, file)
}
```

## List a folder and delete old files

```ts
// pb_hooks/cleanup.pb.ts
import { mkdir, readdir, rm, stat } from "node:fs/promises"
import path from "node:path"

const exportsDir = path.join($app.dataDir(), "exports")

async function deleteOld(days: number) {
  await mkdir(exportsDir, { recursive: true })
  let deleted = 0
  for (const name of await readdir(exportsDir)) {
    const file = path.join(exportsDir, name)
    const age = Date.now() - (await stat(file)).mtimeMs
    if (age > days * 24 * 60 * 60 * 1000) {
      await rm(file, { recursive: true })
      deleted++
    }
  }
  return deleted
}

cronAdd("old-exports", "0 3 * * *", () => deleteOld(7)) // every night at 3
```

`readdir(dir, { recursive: true })` lists the folders inside too, and `{ withFileTypes: true }` says which names are
folders.

## Check whether a file exists

Try to use it, and handle the error. A file can disappear between a check and the next line:

```ts
// pb_hooks/lib/read-or.ts
import { readFile } from "node:fs/promises"

export async function readOr(file: string, fallback: string) {
  try {
    return await readFile(file, "utf8")
  } catch (err: any) {
    if (err.code === "ENOENT") return fallback // no such file
    throw err
  }
}
```

Errors have Node's codes: `ENOENT` (not there), `EEXIST` (already there), `EACCES` (not allowed), `ENOTDIR`, `EISDIR`.

## The web file system

`navigator.storage.getDirectory()` is the browser's private file system. Use it for code that also runs in a browser, or
for a package that expects it:

```ts
// pb_hooks/draft.pb.ts
routerAdd("POST", "/draft", async (e) => {
  const root = await navigator.storage.getDirectory()
  const handle = await root.getFileHandle("draft.txt", { create: true })

  const w = await handle.createWritable()
  await w.write(toString(e.request.body))
  await w.close()

  const file = await handle.getFile()
  return e.json(200, { size: file.size, text: await file.text() })
})
```

```bash
curl -d "first draft" http://127.0.0.1:8090/draft
# {"size":11,"text":"first draft"}
```

Its files are in `pb_data/opfs`, so they're in the app's backups. The app and its workers share it. As in browsers,
`createSyncAccessHandle()` works only in a worker.

## Good to know

- **Large files:** [stream them](streams.md), so they don't have to fit in the app's memory.
- **Not there:** watching files (`watch`) and changing their owner (`chown`).
- **On a host that runs many apps,** `fs` reaches only your app's own folder.
