---
title: Faster WASM modules
description: With one client, WASM modules in PocketOne now answer 1.6 to 13 times as many requests as before. This post covers why they were slow and what I changed.
date: 2026-12-23
author: Ben Allfree
tags: WASM, performance
---

PocketOne can run WASM modules. You write a small program in Rust, Zig, Go or C, build it to a `.pb.wasm` file, put it in `pb_hooks`, and call it from your JavaScript:

```js
routerAdd("POST", "/thumb", async (e) => {
  const photo = new Uint8Array(toBytes(e.request.body))
  const thumb = await $wasm.run.async("thumbnail", photo)
  return e.json(200, thumb)
})
```

When I compared JavaScript, WASM and Go, I found two things in PocketOne that made every module slower than it had to be. One was how it checked the time limit, and the other was that it loaded the module again for each call. Both are fixed.

This is how long the thumbnail module takes to shrink a 2560×1706 photo:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">Before</span>
    <span class="bar-key size">After</span>
  </figcaption>
  <div class="bar-group"><span>Thumbnail</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>735 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 23.6%"></span><span>248 ms</span></div>
    </div>
  </div>
</figure>

### Problem 1: The time limit check

A module gets 5 seconds per call, so that a bug in one can't keep a processor core busy forever. PocketOne runs modules with [wazero](https://wazero.io), a WebAssembly runtime written in Go. To stop a module on time, wazero had the module ask "should I stop?" on every pass of every loop. The module had to leave its own compiled code and call into Go to ask.

Counting the primes below 60,000 is a small loop that runs about 1.4 million times. Each pass does one division, and then it went to Go and back. The trip took much longer than the division.

Now the module counts its loop passes and function calls, and only asks once every 1,000. Counting is a couple of instructions, and 1,000 passes usually take a few microseconds, so a module that never ends still stops within a few milliseconds of its limit.

I tried it on three modules written in Zig. The first counts those primes. The second works out the last six digits of the one millionth Fibonacci number. The third writes 2,000 records as JSON and parses them again. These are requests per second with only this fix, one request at a time. Each row has its own scale:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">Before</span>
    <span class="bar-key size">After</span>
  </figcaption>
  <div class="bar-group"><span>Count primes</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 10.8%"></span><span>29</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>188</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Fibonacci</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 53.9%"></span><span>121</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>157</span></div>
    </div>
  </div>
  <div class="bar-group"><span>JSON</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 22.9%"></span><span>59</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>180</span></div>
    </div>
  </div>
</figure>

Fibonacci gained the least. The compiler put four steps of the calculation in each pass of its loop, so it only asked 250,000 times where the primes asked 1.4 million times.

### Problem 2: Loading the module on every call

Before a module can run, its WebAssembly has to be compiled to machine code for your server's processor. PocketOne did that on the first call and saved the result on disk. But then every call read that file back into memory, set the module up, ran it, and threw it all away. For a small module that's 1 or 2 ms. A module written in Go has 18 MB of machine code, so it took about 45 ms per call before your code even started.

Now the module stays in memory after its first call, and the next call starts it right away. With both fixes, a call to the same Go module takes 2.4 ms.

These are two small modules, one in Rust and one in Go, that take a title and a text and send back a short summary. This is with only this fix, again in requests per second:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">Before</span>
    <span class="bar-key size">After</span>
  </figcaption>
  <div class="bar-group"><span>Small Rust module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 13.5%"></span><span>457</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>2,370</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small Go module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 6.3%"></span><span>21</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>235</span></div>
    </div>
  </div>
</figure>

Keeping modules around takes memory, so there are limits:

- The files of the loaded modules can add up to 10 MB. The machine code is about 4 times the size of the file, so that's about 40 MB of memory at most. When there's no room for another one, the module that hasn't been called for the longest time goes first. You can change it with `MaxModulesMB`.
- A module nobody calls for 5 minutes is unloaded, so one that only runs in a nightly job doesn't take up memory all day.

### Benchmarks

These are the same five modules with both fixes, in requests per second with one request at a time:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">Before</span>
    <span class="bar-key size">After</span>
  </figcaption>
  <div class="bar-group"><span>Count primes</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 8.5%"></span><span>29</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>239</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Fibonacci</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 43.0%"></span><span>121</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>197</span></div>
    </div>
  </div>
  <div class="bar-group"><span>JSON</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 14.2%"></span><span>59</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>291</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small Rust module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 13.6%"></span><span>457</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>2,360</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small Go module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 5.3%"></span><span>21</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>277</span></div>
    </div>
  </div>
</figure>

And this is with 50 clients sending requests at once:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">Before</span>
    <span class="bar-key size">After</span>
  </figcaption>
  <div class="bar-group"><span>Count primes</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 8.9%"></span><span>209</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>1,639</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Fibonacci</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 37.9%"></span><span>776</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>1,435</span></div>
    </div>
  </div>
  <div class="bar-group"><span>JSON</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 18.8%"></span><span>405</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>1,506</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small Rust module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 11.4%"></span><span>664</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>4,060</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Small Go module</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 2.8%"></span><span>26</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>658</span></div>
    </div>
  </div>
</figure>

### Creating a Wazero Fork

wazero has no setting for how often it checks, so I had to change its code. Go lets a program swap one of its libraries for a patched version, but that only works for the program itself. If you build your own app on top of PocketOne, you'd have gotten the original wazero without the fix. So PocketOne now uses [its own copy](https://github.com/pocketonehq/wazero). It's wazero 1.12.0 with that one change.

### How I measured

All of this ran on one M1 Max laptop, with the requests coming from the same machine. "Before" is PocketOne's main branch without these two changes, with the same module files on both sides. Every route was already warm. I took five rounds, switching between the versions, and used the middle result.

It ships in the next PocketOne alpha.
