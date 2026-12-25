---
title: "QuickJS and goja: how the engines differ"
description: PocketBase runs hooks on goja, PocketOne on QuickJS, which works like Node.js. What that changes for a hook file written for PocketBase.
---

# QuickJS and goja: how the engines differ

PocketBase runs `pb_hooks` on goja, which gives each request a JS runtime to itself while it runs. PocketOne runs them on
[QuickJS](index.md), which works like Node.js: one copy of your code serves every request, and other requests run while
one waits. The JS API is the same, so a hook file written for PocketBase runs unchanged unless it relies on one of the
differences below.

## Modules are shared by every request

As in Node.js, a file loaded with `require()` is loaded once and shared, and other requests run while a call such as a
query, `$http.send` or `sleep` waits. So a module's variables are the place for caches, settings and helper functions,
not for one request's data. This works on goja, but on QuickJS another request can
change `user` before it's read back:

```js
// pb_hooks/lib/session.js
let user = null
module.exports = {
  setUser: (u) => { user = u },
  getUser: () => user,
}
```

```js
// pb_hooks/orders.pb.js
routerAdd("GET", "/orders", (e) => {
  const session = require(`${__hooks}/lib/session.js`)
  session.setUser(e.auth.id)
  const orders = $app.findRecordsByFilter("orders", "total > 0") // other requests run here
  return e.json(200, { user: session.getUser(), orders }) // may be another request's user
})
```

Pass the value to the functions that need it, or keep it on the request with `e.set("user", id)` and `e.get("user")`.
Both ways work on either engine.

## JS runs one piece at a time

Also as in Node.js, only one piece of an app's JS runs at any moment, so a loop that computes for 3 seconds holds up the
app's other JS for 3 seconds. Waiting on a query, `sleep()` or `$http.send` holds up nothing. Move heavy work into Go, or set a
[time limit](index.md#6-memory-and-time-limits).

On a multisite host, each app's JS also has a memory and a time limit, and `sleep()` returns after 10 seconds at most.
In an app you run yourself there are none, except that recursion stops at about 40,000 nested calls.

## Hook files run in strict mode

PocketBase runs your handlers in strict mode, so assigning a variable you never declared throws a `ReferenceError`.
PocketOne runs the whole hook file in strict mode, so this also applies at the top of the file, outside any handler: add
the missing `let` or `const`. As in Node.js, a file you load with `require()` is strict only if it starts with
`"use strict"`.

If you can't change the code yet, turn strict mode off for the app:

```yaml
# pocketone.yaml
quickjs:
  strict: false
```

A variable you assign without declaring it is then a global that every request shares, so one request can read another's
value. ES modules (`.pb.mjs`, `.pb.ts`, `.pb.mts`) are always strict.

`"use strict"` still works with `strict: false`, so you can fix and test one piece at a time. Put it on the first line of
a file for the whole file, or first in a handler for that handler:

```js
// pb_hooks/orders.pb.js
routerAdd("GET", "/orders", (e) => {
  "use strict"
  total = 0 // ReferenceError: 'total' is not defined
  return e.json(200, { total })
})
```

When every file runs with it, remove `strict: false`.

On a multisite host, the host sets it for one app, in its instances file:

```yaml
# instances.yaml
instances:
  - id: shop
    hosts: [shop.example.com]
    extensions: { quickjs: { strict: false } }
```

## Listing a record's keys

A record is a Go object with fields and methods. goja lists both as its keys, so `Object.keys(record)`, `{...record}` and
`for (const k in record)` give you some 70 names, most of them methods. On QuickJS methods aren't keys, as with a class in
JavaScript, so you get only the Go fields, such as `id`. The record's own data isn't among the keys on either engine: use
`record.publicExport()` or `record.get("name")`.

## Error text and dates

The JavaScript standard says which type of error to throw, such as `TypeError`, but not what its message says. It also
leaves the format of `toLocaleString()` to each engine, and makes the time zone's name in `String(date)` optional. So each
engine has its own text, and Node.js's differs from both of these. Check an error's type rather than its message, and use
`toISOString()` where you need a fixed date format.

| Code | goja | QuickJS |
|---|---|---|
| Calling a method that doesn't exist | `Object has no member 'foo'` | `not a function` |
| Reading a property of `null` | `Cannot read property 'b' of undefined` | `cannot read property 'b' of null` |
| `JSON.parse("{bad")` | `invalid character 'b' …` | `expecting property name` |
| `String(new Date(0))` | Ends in `GMT-0800 (PST)` | Ends in `GMT-0800` |
| `new Date(0).toLocaleString()` | `12/31/1969, 16:00:00` | `12/31/1969, 04:00:00 PM` |

Errors from PocketBase itself, such as `sql: no rows in result set`, have the same text on both.

## Run hooks on goja

In an app you run yourself, `jsvm: goja` runs your hooks on goja, without PocketOne's JS features
([Going back to goja](index.md#going-back-to-goja)).
