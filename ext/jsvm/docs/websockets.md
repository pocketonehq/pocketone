---
title: WebSockets
description: Connect PocketOne to another server's WebSocket, keep the connection open while the app runs, reconnect when it drops, and pass what arrives to your users.
---

# WebSockets

`WebSocket` connects your app to another server and keeps the connection open, as in browsers. Use it for live feeds:
prices, chat, a device's readings.

To send live updates to your own visitors, use PocketBase's [realtime](/docs/records) subscriptions. PocketOne doesn't
accept WebSocket connections.

## Listen while the app runs

A WebSocket opened at the top of a hook file stays open while the app runs. This one counts new posts on Bluesky:

```ts
// pb_hooks/posts.pb.ts
let posts = 0
let wait = 1000

function connect() {
  const ws = new WebSocket("wss://jetstream2.us-east.bsky.network/subscribe?wantedCollections=app.bsky.feed.post")
  ws.onopen = () => { wait = 1000 }
  ws.onmessage = (event) => {
    if (JSON.parse(event.data).commit?.operation === "create") posts++
  }
  ws.onclose = () => { // also after a failed connection
    setTimeout(connect, wait)
    wait = Math.min(wait * 2, 60_000)
  }
}
connect()

routerAdd("GET", "/posts", (e) => e.json(200, { posts }))
```

The open connection never times out. No JS runs while it waits, and each message is a task of its own, so a
[time limit](index.md#6-memory-and-time-limits), if your app has one, counts only the handling of one message.

Connections drop: servers restart and networks fail. `onclose` connects again, waiting longer each time it fails.

To pass what arrives to your visitors, save it in a collection. Everyone subscribed to that collection gets it.
When messages arrive quickly, collect them and save once a second instead of saving each one.

## Ask and get an answer

One opened in a request closes when the request is answered. Wrap it in a promise to wait for a reply:

```ts
// pb_hooks/lib/ask.ts
export function ask(url: string, question: string): Promise<string> {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(url)
    const timer = setTimeout(() => { ws.close(); reject(new Error("no answer in 5 seconds")) }, 5000)
    ws.onopen = () => ws.send(question)
    ws.onmessage = (event) => { clearTimeout(timer); ws.close(); resolve(event.data) }
    ws.onerror = () => { clearTimeout(timer); reject(new Error(`can't reach ${url}`)) }
  })
}
```

## Good to know

- **Binary messages** arrive as a `Blob`. Set `ws.binaryType = "arraybuffer"` to get an `ArrayBuffer`.
- **Each hook reload starts over:** connections opened at the top of a hook file close, and the new code opens its own.
- **On a host that runs many apps,** the host's network rules apply, as for `fetch`.
