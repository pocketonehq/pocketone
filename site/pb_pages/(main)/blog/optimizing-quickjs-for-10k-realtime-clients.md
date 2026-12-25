---
title: "Optimizing QuickJS to support 10k realtime clients in one PocketOne app"
description: I changed how PocketOne runs your pb_hooks, so a hook that's waiting on something no longer holds up the others. In my test, one app kept 10,000 realtime clients connected using 1.2 GB of memory. I also compared it with goja, the JS engine PocketBase uses.
date: 2026-12-23
author: Ben Allfree
tags: JSVM, performance, realtime
---

This one started with a bug report on Discord. A chat app had a hook on `messages`, an enrich hook on `users`, and a few people connected to realtime. Someone would post a message and the whole app would hang, logins included.

I had a small fix for it, and I didn't like it. It stopped that one hang, but 20 realtime clients behind a JavaScript middleware could still lock up the app. I come from Node, where one process can hold thousands of open connections and nobody thinks about it. So I threw the small fix out and changed how the engine waits.

An app can now hold 10,000 realtime clients behind a JavaScript middleware. I ran that on my laptop, and the server used 1.2 GB of memory.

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

Nearly every app uses those things, and not many need two hooks computing at the same time.

The catch with one VM is that a waiting hook has to let the others run. Node does that, but PocketOne only did it for some calls, and `e.next()` wasn't one of them. That's what caused the bug.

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

I took the workaround out. Every hook is now a coroutine, which is a function with a stack of its own. It can be paused in the middle of a plain, synchronous call and carry on later from the same line.

Think of a meeting with one microphone. Only the person holding it can talk, just like only one hook can run JavaScript at a time. Now and then somebody has to make a phone call before they can go on.

- **With a plain `e.next()` in the old engine**, they held on to the microphone during the call, and everybody sat there.
- **With the old workaround**, they lent it to the next person, and had to get it back from that same person. If that person had lent it on too, they waited for the whole chain.
- **Now** they put the microphone down, make the call, and get back in line when they're done. Everybody keeps their own notes, so they know where they left off.

A hook puts the microphone down when it calls into Go for something that can take a while: the database, the network, files, or `e.next()`. Quick calls, like reading a field from a record, hold on to it. JavaScript has nothing to do while Go works on it, so the VM can go to somebody else:

1. The hook calls `e.next()`. The engine puts its stack to one side and gives the VM to the next hook in line.
2. Go does the work. The hook is still waiting for it, but it isn't holding the VM.
3. The answer comes back. The hook gets in line, gets the VM and its own stack back, and carries on.

Your hook still waits on that line like it always did, but the VM can run other hooks in the meantime.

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
<svg viewBox="0 0 640 350" role="img" aria-label="With 200 clients the new engine answers 1,898 requests a second and the old one 21. The old one peaks at 96 with 10 clients.">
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
<polyline class="before" points="60.4,298.6 69.8,293.5 81.5,287.0 105.0,293.1 175.5,296.4 293.0,297.2 528.0,297.2"/>
<g class="before"><title>Old engine, 1 client: 10 requests a second</title><circle class="hit" cx="60.4" cy="298.6" r="12"/><circle cx="60.4" cy="298.6" r="4.5"/></g>
<g class="before"><title>Old engine, 5 clients: 48 requests a second</title><circle class="hit" cx="69.8" cy="293.5" r="12"/><circle cx="69.8" cy="293.5" r="4.5"/></g>
<g class="before"><title>Old engine, 10 clients: 96 requests a second</title><circle class="hit" cx="81.5" cy="287.0" r="12"/><circle cx="81.5" cy="287.0" r="4.5"/></g>
<g class="before"><title>Old engine, 20 clients: 51 requests a second</title><circle class="hit" cx="105.0" cy="293.1" r="12"/><circle cx="105.0" cy="293.1" r="4.5"/></g>
<g class="before"><title>Old engine, 50 clients: 27 requests a second</title><circle class="hit" cx="175.5" cy="296.4" r="12"/><circle cx="175.5" cy="296.4" r="4.5"/></g>
<g class="before"><title>Old engine, 100 clients: 21 requests a second</title><circle class="hit" cx="293.0" cy="297.2" r="12"/><circle cx="293.0" cy="297.2" r="4.5"/></g>
<g class="before"><title>Old engine, 200 clients: 21 requests a second</title><circle class="hit" cx="528.0" cy="297.2" r="12"/><circle cx="528.0" cy="297.2" r="4.5"/></g>
<text class="name" x="542" y="280">Old engine</text><text x="542" y="298">21/s</text>
<polyline class="after" points="60.4,298.6 69.8,293.4 81.5,286.9 105.0,273.9 175.5,234.7 293.0,170.1 528.0,43.8"/>
<g class="after"><title>New engine, 1 client: 10 requests a second</title><circle class="hit" cx="60.4" cy="298.6" r="12"/><circle cx="60.4" cy="298.6" r="4.5"/></g>
<g class="after"><title>New engine, 5 clients: 49 requests a second</title><circle class="hit" cx="69.8" cy="293.4" r="12"/><circle cx="69.8" cy="293.4" r="4.5"/></g>
<g class="after"><title>New engine, 10 clients: 97 requests a second</title><circle class="hit" cx="81.5" cy="286.9" r="12"/><circle cx="81.5" cy="286.9" r="4.5"/></g>
<g class="after"><title>New engine, 20 clients: 193 requests a second</title><circle class="hit" cx="105.0" cy="273.9" r="12"/><circle cx="105.0" cy="273.9" r="4.5"/></g>
<g class="after"><title>New engine, 50 clients: 484 requests a second</title><circle class="hit" cx="175.5" cy="234.7" r="12"/><circle cx="175.5" cy="234.7" r="4.5"/></g>
<g class="after"><title>New engine, 100 clients: 962 requests a second</title><circle class="hit" cx="293.0" cy="170.1" r="12"/><circle cx="293.0" cy="170.1" r="4.5"/></g>
<g class="after"><title>New engine, 200 clients: 1,898 requests a second</title><circle class="hit" cx="528.0" cy="43.8" r="12"/><circle cx="528.0" cy="43.8" r="4.5"/></g>
<text class="name" x="542" y="41">New engine</text><text x="542" y="59">1,898/s</text>
</svg>
<details><summary>The numbers</summary><table><thead><tr><th>Clients</th><th>Old engine</th><th>New engine</th></tr></thead><tbody><tr><td>1</td><td>10</td><td>10</td></tr><tr><td>5</td><td>48</td><td>49</td></tr><tr><td>10</td><td>96</td><td>97</td></tr><tr><td>20</td><td>51</td><td>193</td></tr><tr><td>50</td><td>27</td><td>484</td></tr><tr><td>100</td><td>21</td><td>962</td></tr><tr><td>200</td><td>21</td><td>1,898</td></tr></tbody></table></details>
</figure>

The old engine did fine up to about 10 clients. Past that, hooks were stacked on top of each other and waiting for the ones above, and it dropped to around 20 requests a second. The new one keeps going up as clients are added. I stopped at 200 clients, so I don't know where that line bends.

I ran the same thing on goja, the engine PocketBase uses, which PocketOne also includes. It gave nearly the same numbers as the new engine.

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
      <div class="bar-line size"><span class="bar" style="--w: 9.4%"></span><span>1.2 GB</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70%"></span><span>8.9 GB</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Slowest of ten saves</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 19.6%"></span><span>3.8 s</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70%"></span><span>13.6 s</span></div>
    </div>
  </div>
</figure>

`.async` is a PocketOne addition, so on goja the middleware used a plain `e.next()`. I ran that version on QuickJS too. It took about the same time, 3.9 seconds, and a bit more memory, 1.3 GB, with the app's memory limit raised to 512 MB.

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

The pool helps when a lot of hooks are computing at the same time, because goja can run them on more than one core.

### QuickJS and goja speed

I timed the two engines in two ways. With one request at a time, only one hook is running, so you see how fast the engine itself is. With 50 at once, you also see how well it spreads the work over the cores. Both charts show requests per second, and longer bars are better. Each route has its own scale, so compare the bars within a route. QuickJS here is the new engine.

<figure class="bar-chart">
  <figcaption>
    One request at a time
    <span class="bar-key size">QuickJS</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Database query</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 59.2%"></span><span>6,000</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>7,100</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small JSON reply</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 66.8%"></span><span>12,500</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>13,100</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Heavy JSON work</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>430</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 26.0%"></span><span>160</span></div>
    </div>
  </div>
</figure>

Small replies are about even, because almost all of that time is spent on the HTTP request and not in the hook. goja is about 20% ahead on database queries. It's written in Go, so a hook can use the records Go returns directly. QuickJS keeps its own memory, so calls and results have to be converted on the way in and out. On the heavy JSON work, nearly all the time is spent inside the engine, and QuickJS is more than twice as fast.

<figure class="bar-chart">
  <figcaption>
    50 requests at once
    <span class="bar-key size">QuickJS</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Waits 100 ms</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 69.9%"></span><span>484</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>485</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Database query</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 31.0%"></span><span>12,800</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>28,900</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small JSON reply</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 38.4%"></span><span>45,200</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>82,500</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Heavy JSON work</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 54.8%"></span><span>450</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>575</span></div>
    </div>
  </div>
</figure>

With 50 requests at once, goja answers about twice as many database queries and small replies, because it can run hooks on all the cores and QuickJS runs them on one. It also passes QuickJS on the heavy JSON work, by about 30%, even though QuickJS is more than twice as fast at a single request.

I also found something slow in the new engine while I was measuring. It needs to know which goroutine it's running on, and it was asking Go to write out a whole stack trace to find that out. That took about a third of the time on a small request. Now it reads the number directly.

### Choosing between QuickJS, goja, WASM and Go

There are four ways to run your code in PocketOne. Your hooks run on QuickJS, or on goja if you switch to it. From a QuickJS hook you can also call a WASM module, or a function written in Go.

| | QuickJS | goja | WASM from QuickJS | Go from QuickJS |
| --- | --- | --- | --- | --- |
| You write | JavaScript or TypeScript | JavaScript | C, Rust, Zig, Go and others | Go |
| It goes in | `pb_hooks` | `pb_hooks` | `pb_hooks`, compiled | Your own PocketOne build |
| Computing at once | One hook | One per core | One call, or one per [worker](/docs/quickjs/workers) | One per core |
| Can use your app's data | Yes | Yes | Only what the hook gives it | Yes |

There are two things to compare here: how fast each one gets through a single job, and how many jobs it can do at the same time. I tested them separately. All three charts show requests per second, so a longer bar is faster. The WASM modules are written in Zig, and I ran every route under load before I started timing, so nothing here includes a first call.

**A single job.** This one works out the last six digits of the one millionth Fibonacci number. Every step needs the two numbers before it, so the work can't be split up and extra cores don't help. I sent one request at a time:

<figure class="bar-chart">
  <figcaption>One request at a time: Fibonacci, requests per second</figcaption>
  <div class="bar-group"><span>QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 4.7%"></span><span>20</span></div>
    </div>
  </div>
  <div class="bar-group"><span>goja</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 1.9%"></span><span>8</span></div>
    </div>
  </div>
  <div class="bar-group"><span>WASM from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 49.5%"></span><span>213</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Go from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>301</span></div>
    </div>
  </div>
</figure>

QuickJS is more than twice as fast as goja here. WASM and Go are compiled to machine code, so they're much faster than both.

The second job is the heavy JSON route from above, also one request at a time. It builds a list of 2,000 items in JavaScript, then runs it through `JSON.stringify` and `JSON.parse`. On QuickJS those two take about 60% of the time, and PocketOne runs them in Go instead of in the engine:

<figure class="bar-chart">
  <figcaption>One request at a time: heavy JSON work, requests per second</figcaption>
  <div class="bar-group"><span>QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 53.5%"></span><span>422</span></div>
    </div>
  </div>
  <div class="bar-group"><span>goja</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 20.0%"></span><span>158</span></div>
    </div>
  </div>
  <div class="bar-group"><span>WASM from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 40.2%"></span><span>317</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Go from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>552</span></div>
    </div>
  </div>
</figure>

That keeps QuickJS close to Go and ahead of WASM. The WASM module has to bring its own JSON code.

**Many jobs at once.** Here 50 clients each ask for a count of the prime numbers below 60,000. The requests have nothing to do with each other, so they can all run at the same time if there are cores for them:

<figure class="bar-chart">
  <figcaption>50 requests at once: counting primes, requests per second</figcaption>
  <div class="bar-group"><span>QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 0.2%"></span><span>16</span></div>
    </div>
  </div>
  <div class="bar-group"><span>goja</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 0.5%"></span><span>40</span></div>
    </div>
  </div>
  <div class="bar-group"><span>WASM from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 20.6%"></span><span>1,710</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Go from QuickJS</span>
    <div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>5,800</span></div>
    </div>
  </div>
</figure>

goja gets ahead of QuickJS because it runs on all the cores and QuickJS runs one hook at a time. With a single client QuickJS does the same 16 a second and goja does 7. WASM and Go also use more than one core, and each count takes them much less time. The WASM calls here ran beside the hooks, up to 8 at once; to get that in your app, call the module from [workers](/docs/quickjs/workers).

**Start with QuickJS.** Running hooks in parallel helps when they're all busy computing. Most hooks aren't. They check a field, save a record, call another service and wait for the answer. While they wait, one VM can serve everybody else, and that's how Node gets by with one thread. Saves don't gain much from parallel JavaScript either, because SQLite does one write at a time. And more than 12,000 database requests a second is already a lot for one app.

What you notice every day is the code. Helpers at the top of the file, a shared cache, `import`, TypeScript and `await` come up in every project. That matters more to me than raw concurrency.

**Use Go when a hook spends its time computing.** You write the slow part as an [extension](/docs/writing-an-extension), give it a name your hooks can call, and compile it into your build. Your other hooks keep running while it works. If it's something other people could use, [send it in](/docs/writing-an-extension#contributing-an-extension) and it can become part of PocketOne.

**Use WASM when you don't want to build your own PocketOne**, or when the code you need already exists in something like C or Rust. You put the compiled [module](/docs/quickjs/webassembly) in `pb_hooks`, load it with `require()` or `import`, and call its `run()`. Your other hooks wait during a call, so put a long one in a [worker](/docs/quickjs/workers). A module [stays loaded after its first call](/blog/faster-wasm-modules), but every call runs it with new, empty memory. It can't remember anything from the last call, and one request's data can't end up in another's. It helps most when the work is in your own code. If the hook spends its time in something like `JSON.parse`, plain JavaScript can be faster, as the JSON chart shows.

**Use goja if you want PocketBase's own engine**, or if many of your hooks compute at the same time and you want to keep that work in JavaScript. A single hook takes longer on goja, but it can run one on every core. `--jsvm=goja` switches to it. WASM modules and functions from extensions aren't available in goja hooks.

### Tips for writing hooks

- **Globals can change while you wait.** Other hooks run in the meantime, so read a shared value again after a call that waits.
- **A long computation in JavaScript still holds up the app's other hooks.** If a hook spends two seconds in a loop, every other hook waits those two seconds, because it never calls anything that lets them run.

All of this was on one M1 Max laptop, with the clients and the server on the same machine, so treat the numbers as a comparison and not as what your server will do. Other programs were running too, which slows some runs down, so for the QuickJS and goja charts I ran each route more than 35 times on both engines and used the third fastest run. For the charts with all four options it's the third fastest of at least 9 runs. The 100 ms route is the average of four runs.

It ships in the next PocketOne alpha. There's more about writing hooks this way in [QuickJS hooks](/docs/quickjs#middleware-and-realtime-connections).
