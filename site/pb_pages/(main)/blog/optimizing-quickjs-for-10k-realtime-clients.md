---
title: "Optimizing QuickJS to support 10k realtime clients in one PocketOne app"
description: I changed how PocketOne runs your pb_hooks, so a hook that's waiting on something no longer holds up the others. In my test, one app kept 10,000 realtime clients connected using 1.1 GB of memory. I also compared it with goja, the JS engine PocketBase uses.
date: 2026-12-22
author: Ben Allfree
tags: JSVM, performance, realtime
---

This one started with a bug report on Discord. A chat app had a hook on `messages`, an enrich hook on `users`, and a few people connected to realtime. Someone would post a message and the whole app would hang, logins included.

I had a small fix for it, and I didn't like it. It stopped that one hang, but 20 realtime clients behind a JavaScript middleware could still lock up the app. I come from Node, where one process can hold thousands of open connections and nobody thinks about it. So I threw the small fix out and changed how the engine waits.

An app can now hold 10,000 realtime clients behind a JavaScript middleware. I ran that on my laptop, and the server used 1.1 GB of memory.

### Why PocketOne uses one VM

PocketBase runs hooks on an engine called goja, and it keeps a pool of JavaScript VMs. Each VM loads its own copy of your hook files, and each call to a handler goes to whichever VM is free. That's how it runs hooks in parallel.

It also decides how you write your code. A handler runs on its own, away from the file it was written in, so it can't see the variables and functions at the top of that file. Take this one:

```js
let hits = 0
const greet = (name) => `hi ${name}`

routerAdd("GET", "/hits", (e) => {
  hits++
  return e.json(200, { hits, msg: greet("there") })
})
```

On goja that route answers with a 400, because `hits` and `greet` aren't there when the handler runs. The way to write it is to put your helpers in another file and `require()` them inside every handler, and to keep anything you want to share between requests in the database or in `$app.store()`.

I wanted hooks to work like a Node app, so when I moved PocketOne to QuickJS I gave each app one VM. The code above just works, and the second request gets `hits: 2`. There's one copy of your code and one set of globals. You can keep a cache in a variable. Only one piece of JavaScript runs at a time, so two requests can't change that variable at the same moment.

It's also the JavaScript you'd write anywhere else today. You can `import` and `export`, use packages from `node_modules`, write hooks in TypeScript, `await` things, and set timers. Existing PocketBase hooks still run the way they are. And with one VM there's one place to put a limit, so a runaway script gets stopped at its app's memory cap.

Nearly every app uses those things. Far fewer need two hooks computing at the same instant.

One VM does ask for one thing in return. When a hook is waiting, it has to get out of the way so the others can run. Node does that, and PocketOne only did it some of the time. That's where the bug was.

### Why the app hung

JavaScript runs one thing at a time. When a function calls another one, it stops on that line until the call returns, and everything it was in the middle of stays on the engine's call stack.

`e.next()` is a plain function call like that. In a create hook, it saves the record and then comes back so your code can carry on:

```js
onRecordCreateRequest((e) => {
  // before the save
  e.next()
  // after the save
}, "messages")
```

It looks like `next()` in Express, and it's close. Both run the rest of the chain and then come back to your code. The difference is what happens when something in the chain has to wait. In Express, a handler that waits for a query gives control back right there, so `next()` returns and your code carries on before the query is done. Koa has `await next()` for when you want to wait for it.

In PocketBase, `e.next()` always waits. It comes back when the save is done. That's useful, because the code after it knows the record is there. But it means your hook sits on that line and waits. `$app.save()` and `$http.send()` work the same way. On goja that only holds up the one hook, because it has a VM to itself. With a single VM, it can hold up everybody.

Node has calls like that too. `readFileSync` comes back when the file has been read, and the whole process waits for the disk. Node can serve everyone from one thread because hardly anybody uses those. Nearly everything that waits takes a callback or gives you a promise to `await`, so the function gets off the stack and other code can run.

PocketOne has asynchronous versions of these calls too. If you write `await e.next.async()`, other hooks can run until it's done. But you have to know about it and change your code to use it. Hooks written for PocketBase use the plain call, and most people will reach for the plain call anyway. While a hook was inside a plain `e.next()`, the VM was busy, and none of the app's other JavaScript could run.

In the chat app that went in a circle:

1. Someone posts a message. The create hook calls `e.next()` and waits for the save to finish.
2. The save sends the new message to the realtime clients, with its author included.
3. Including the author runs the enrich hook on `users`, which is JavaScript, so it needs the VM.
4. The VM is still inside the create hook, waiting for the save.

The save was waiting for the VM and the VM was waiting for the save. Any login that needed a hook got in line behind them, until it all timed out.

### The old workaround

The old engine had a workaround for this. Some calls were marked as slow, like `sleep` and database queries. While a hook waited on one of those, the engine started the next hook on top of it.

It kind of worked. JavaScript uses a call stack to remember where it is in your code, and all of those hooks were sharing one stack. So the newest hook had to finish before the one under it could carry on, even if the older one had its answer long ago. With enough requests, everybody ended up waiting for somebody else.

It also had to stop somewhere, because a stack has a fixed size. The limit was 16 hooks. After that, the next one to wait kept the VM to itself until it was done. There's nothing special about 16. A higher number would only have made a taller stack with the same problem.

`e.next()` wasn't marked as slow, which is why the chat app hung. My small fix was to mark it. That's fine for a save that takes a few milliseconds. But a realtime connection is one long request, and a middleware around it sits in `e.next()` for as long as the client stays connected. Sixteen people with the chat open was enough to use up the stack.

### What replaced it

The workaround is gone. Every hook is now a coroutine, which is a function with a stack of its own. It can be paused in the middle of a plain, synchronous call and carry on later from the same line.

Think of a meeting with one microphone. Only the person holding it can talk, just like only one hook can run JavaScript at a time. Now and then somebody has to make a phone call before they can go on.

- **With a plain `e.next()` in the old engine**, they held on to the microphone during the call, and everybody sat there.
- **With the old workaround**, they lent it to the next person, and had to get it back from that same person. If that person had lent it on too, they waited for the whole chain.
- **Now** they put the microphone down, make the call, and get back in line when they're done. Everybody keeps their own notes, so they know where they left off.

A hook puts the microphone down when it calls into Go for something that can take a while: the database, the network, files, or `e.next()`. Quick calls, like reading a field from a record, hold on to it. JavaScript has nothing to do while Go works on it, so the VM can go to somebody else:

1. The hook calls `e.next()`. The engine puts its stack to one side and gives the VM to the next hook in line.
2. Go does the work. The hook is still waiting for it, but it isn't holding the VM.
3. The answer comes back. The hook gets in line, gets the VM and its own stack back, and carries on.

So the call is still synchronous for your hook. It just isn't synchronous for the VM anymore.

Node can't do this with a synchronous call. It has one stack and an event loop. An `await` takes a function off the stack, and the event loop calls it back when the answer is there. `readFileSync` stays on the stack, so everybody waits.

QuickJS doesn't come with an event loop, and PocketOne didn't need to write one for this. Every request in Go already runs on its own goroutine, and Go is good at having thousands of those waiting around. I let each hook run on the goroutine of its request, and Go does the scheduling.

### When you still need async

You don't need `.async()` to keep your app responsive anymore. A plain call lets other hooks run too. It's still there, and it's useful for two things.

The first is doing several things at once in the same hook. Plain calls run one after the other, and this runs them together:

```js
const [a, b] = await Promise.all([
  $http.send.async({ url: "https://example.com/a" }),
  $http.send.async({ url: "https://example.com/b" }),
])
```

The second is holding a lot of long connections. A hook that's paused in a plain call keeps its whole stack, and one that's paused at an `await` takes less memory. With the default 64 MB limit, a middleware with a plain `e.next()` got to about 2,600 realtime clients. With `await e.next.async()` it held all 10,000.

You also still use `await` for anything that gives you a promise, like a timer or an npm package with an async API.

### Speed when hooks wait

Here's a route that waits 100 ms before it answers, which is about what calling another service looks like:

```js
routerAdd("GET", "/wait", (e) => {
  sleep(100)
  return e.json(200, { ok: true })
})
```

<figure class="line-chart">
<figcaption>Requests per second when each request waits 100 ms, by number of clients</figcaption>
<svg viewBox="0 0 640 350" role="img" aria-label="With 200 clients the new engine answers 1,922 requests a second and the old one 22. The old one peaks at 97 with 10 clients.">
<line class="grid" x1="58" x2="528" y1="300" y2="300"/><text x="48" y="305" text-anchor="end">0</text>
<line class="grid" x1="58" x2="528" y1="232" y2="232"/><text x="48" y="238" text-anchor="end">500</text>
<line class="grid" x1="58" x2="528" y1="165" y2="165"/><text x="48" y="170" text-anchor="end">1,000</text>
<line class="grid" x1="58" x2="528" y1="98" y2="98"/><text x="48" y="102" text-anchor="end">1,500</text>
<line class="grid" x1="58" x2="528" y1="30" y2="30"/><text x="48" y="35" text-anchor="end">2,000</text>
<text x="58" y="322" text-anchor="middle">0</text>
<text x="176" y="322" text-anchor="middle">50</text>
<text x="293" y="322" text-anchor="middle">100</text>
<text x="410" y="322" text-anchor="middle">150</text>
<text x="528" y="322" text-anchor="middle">200</text>
<text x="293" y="345" text-anchor="middle">clients at the same time</text>
<polyline class="before" points="60.4,298.6 69.8,293.5 81.5,286.9 105.0,293.1 175.5,296.9 293.0,297.2 528.0,297.0"/>
<g class="before"><title>Old engine, 1 client: 10 requests a second</title><circle class="hit" cx="60.4" cy="298.6" r="12"/><circle cx="60.4" cy="298.6" r="4.5"/></g>
<g class="before"><title>Old engine, 5 clients: 48 requests a second</title><circle class="hit" cx="69.8" cy="293.5" r="12"/><circle cx="69.8" cy="293.5" r="4.5"/></g>
<g class="before"><title>Old engine, 10 clients: 97 requests a second</title><circle class="hit" cx="81.5" cy="286.9" r="12"/><circle cx="81.5" cy="286.9" r="4.5"/></g>
<g class="before"><title>Old engine, 20 clients: 51 requests a second</title><circle class="hit" cx="105.0" cy="293.1" r="12"/><circle cx="105.0" cy="293.1" r="4.5"/></g>
<g class="before"><title>Old engine, 50 clients: 23 requests a second</title><circle class="hit" cx="175.5" cy="296.9" r="12"/><circle cx="175.5" cy="296.9" r="4.5"/></g>
<g class="before"><title>Old engine, 100 clients: 21 requests a second</title><circle class="hit" cx="293.0" cy="297.2" r="12"/><circle cx="293.0" cy="297.2" r="4.5"/></g>
<g class="before"><title>Old engine, 200 clients: 22 requests a second</title><circle class="hit" cx="528.0" cy="297.0" r="12"/><circle cx="528.0" cy="297.0" r="4.5"/></g>
<text class="name" x="542" y="280">Old engine</text><text x="542" y="298">22/s</text>
<polyline class="after" points="60.4,298.6 69.8,293.4 81.5,286.8 105.0,273.8 175.5,234.8 293.0,168.0 528.0,40.5"/>
<g class="after"><title>New engine, 1 client: 10 requests a second</title><circle class="hit" cx="60.4" cy="298.6" r="12"/><circle cx="60.4" cy="298.6" r="4.5"/></g>
<g class="after"><title>New engine, 5 clients: 49 requests a second</title><circle class="hit" cx="69.8" cy="293.4" r="12"/><circle cx="69.8" cy="293.4" r="4.5"/></g>
<g class="after"><title>New engine, 10 clients: 98 requests a second</title><circle class="hit" cx="81.5" cy="286.8" r="12"/><circle cx="81.5" cy="286.8" r="4.5"/></g>
<g class="after"><title>New engine, 20 clients: 194 requests a second</title><circle class="hit" cx="105.0" cy="273.8" r="12"/><circle cx="105.0" cy="273.8" r="4.5"/></g>
<g class="after"><title>New engine, 50 clients: 483 requests a second</title><circle class="hit" cx="175.5" cy="234.8" r="12"/><circle cx="175.5" cy="234.8" r="4.5"/></g>
<g class="after"><title>New engine, 100 clients: 978 requests a second</title><circle class="hit" cx="293.0" cy="168.0" r="12"/><circle cx="293.0" cy="168.0" r="4.5"/></g>
<g class="after"><title>New engine, 200 clients: 1,922 requests a second</title><circle class="hit" cx="528.0" cy="40.5" r="12"/><circle cx="528.0" cy="40.5" r="4.5"/></g>
<text class="name" x="542" y="38">New engine</text><text x="542" y="56">1,922/s</text>
</svg>
<details><summary>The numbers</summary><table><thead><tr><th>Clients</th><th>Old engine</th><th>New engine</th></tr></thead><tbody><tr><td>1</td><td>10</td><td>10</td></tr><tr><td>5</td><td>48</td><td>49</td></tr><tr><td>10</td><td>97</td><td>98</td></tr><tr><td>20</td><td>51</td><td>194</td></tr><tr><td>50</td><td>23</td><td>483</td></tr><tr><td>100</td><td>21</td><td>978</td></tr><tr><td>200</td><td>22</td><td>1,922</td></tr></tbody></table></details>
</figure>

The old engine did fine up to about 10 clients. Past that, hooks were stacked on top of each other and waiting for the ones above, and it dropped to around 20 requests a second. The new one keeps going up as clients are added. I stopped at 200 clients, so I don't know where that line bends.

I ran the same thing on goja, the engine PocketBase uses, which PocketOne also includes. It lands on the same line as the new engine.

### Memory and speed with 10,000 clients

For this one I wrote a small client that opens 10,000 realtime connections, 100 at a time, all subscribed to `messages/*` with the author expanded. The app has a middleware around every request and the same hooks as the chat app in the bug report:

```js
routerUse(async (e) => {
  const start = Date.now()
  await e.next.async()
  const took = Date.now() - start
})
onRecordEnrich((e) => {
  e.record.set("name", "enriched")
  e.next()
}, "users")
onRecordCreateRequest((e) => { e.next() }, "messages")
```

Then I saved ten messages at the same time. That's 100,000 events, and the enrich hook runs for every one of them. On both engines all 10,000 clients connected and every event arrived.

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key size">QuickJS, new engine</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Peak server memory</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 9%"></span><span>1.1 GB</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70%"></span><span>8.8 GB</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Slowest of ten saves</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 20%"></span><span>3.7 s</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70%"></span><span>12.9 s</span></div>
    </div>
  </div>
</figure>

`.async` is a PocketOne addition, so on goja the middleware used a plain `e.next()`. I ran that version on QuickJS too. It took the same 3.7 seconds and a bit more memory, 1.4 GB, with the app's memory limit raised to 512 MB.

Nearly four seconds is still a long time to wait for a chat message, so I wouldn't put 10,000 people in one room with an enrich hook. With 1,000 clients the slowest save took 0.4 seconds.

### How QuickJS and goja differ

The pool and the single VM explain most of these numbers.

On goja, every hook call gets a VM to itself and keeps it until the call is done, waiting included. There are 15 ready by default, and when they're all busy it makes another one. So 10,000 waiting connections need 10,000 VMs. On QuickJS they share one, and each waiting hook costs a small stack.

| | QuickJS | goja |
| --- | --- | --- |
| VMs | One per app | A pool, more when it's busy |
| While a hook waits | Other hooks use the VM | The hook keeps its VM |
| Hooks computing at once | One | As many as you have cores |
| Globals | Shared by all hooks | One copy per VM |

The pool pays off when hooks compute, because they can use more than one core.

### QuickJS and goja speed

These are requests per second with 50 clients. Each route has its own scale, so compare the bars within a route:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">QuickJS before</span>
    <span class="bar-key size">QuickJS now</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Waits 100 ms</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 3.3%"></span><span>23</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 67.3%"></span><span>473</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>492</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Database query</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 10.8%"></span><span>5,400</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 29.7%"></span><span>14,800</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>34,900</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small JSON reply</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 4.9%"></span><span>5,600</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 31.5%"></span><span>35,800</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>79,500</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Heavy JSON work</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 10.6%"></span><span>80</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 11.1%"></span><span>84</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>529</span></div>
    </div>
  </div>
</figure>

goja is well ahead when a lot of hooks are computing at the same time, because it can spread them over all the cores. QuickJS runs them on one. With a single client there's only one hook to run at a time, and most of the gap goes away:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key size">QuickJS now</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Database query</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 59.9%"></span><span>7,100</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>8,300</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small JSON reply</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>12,300</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>12,300</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Heavy JSON work</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 36.3%"></span><span>81</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>156</span></div>
    </div>
  </div>
</figure>

The heavy JSON work is the exception. goja is still about twice as fast there, even one request at a time. QuickJS is written in C, and PocketOne uses a version translated to Go so that builds don't need a C compiler. The translation makes it slower at pure computing.

The first time I ran these, QuickJS did 14,100 small replies a second and 8,000 queries. I profiled it to see why, and about a third of the time on a small request went to one line of the new engine. It needs to know which goroutine it's running on, and it was asking Go to write out a whole stack trace to find that out. Now it reads the number directly. The saves with 10,000 clients went from 5.9 seconds to 3.7.

### Which engine to use

goja is faster in most of those charts, and I'd still pick QuickJS for almost any app.

Running hooks in parallel helps when they're all busy computing. Most hooks aren't. They check a field, save a record, call another service and wait for the answer. While they wait, one VM can serve everybody else, and that's how Node gets by with one thread. Saves don't gain much from parallel JavaScript either, because SQLite does one write at a time. And nearly 15,000 database requests a second is already a lot for one app.

What you notice every day is the code. Helpers at the top of the file, a shared cache, `import`, TypeScript and `await` come up in every project. That matters more to me than raw concurrency.

If your hooks really do spend their time computing, that's usually a sign the work belongs in Go. In PocketOne that's an [extension](/docs/writing-an-extension). You write the slow part in Go, give it a name your hooks can call, and compile it into your build. It runs on all your cores, and your other hooks keep running while it works. I tried it with the heavy JSON route from the charts. I moved the work into a Go function and called that from a QuickJS hook. These are requests per second with 50 clients:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key size">JavaScript on QuickJS</span>
    <span class="bar-key later">JavaScript on goja</span>
    <span class="bar-key first">Go, called from QuickJS</span>
  </figcaption>
  <div class="bar-group"><span>Heavy JSON work</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 2.5%"></span><span>84</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 15.4%"></span><span>529</span></div>
      <div class="bar-line first"><span class="bar" style="--w: 70.0%"></span><span>2,400</span></div>
    </div>
  </div>
</figure>

If your extension is something other people could use, [send it in](/docs/writing-an-extension#contributing-an-extension) and it can become part of PocketOne.

goja is still included. `--jsvm=goja` switches to it if you want PocketBase's own engine, or if you have a lot of parallel computing to do and don't want to write Go.

### Tips for writing hooks

- **Globals can change while you wait.** Other hooks run in the meantime, so read a shared value again after a call that waits.
- **A long computation in JavaScript still holds up the app's other hooks.** Only waiting steps aside.

All of this was on one M1 Max laptop, with the clients and the server on the same machine, so treat the numbers as a comparison and not as what your server will do.

It ships in the next PocketOne alpha. There's more about writing hooks this way in [QuickJS hooks](/docs/quickjs#middleware-and-realtime-connections).
