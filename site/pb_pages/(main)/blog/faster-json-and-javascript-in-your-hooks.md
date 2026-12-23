---
title: Faster JSON and JavaScript in your hooks
description: JSON.stringify in a PocketOne hook now runs 19 times as fast as it did, JSON.parse about 4 times, and most other JavaScript about twice. Here's what changed, with charts, and where goja is still ahead.
date: 2026-12-23
author: Ben Allfree
tags: JSVM, performance, QuickJS
---

PocketOne runs your hooks on QuickJS, and PocketBase runs them on an engine called goja. When I compared the two, QuickJS was slow at heavy JSON. goja did the same work in less than half the time, and I got curious about where the time was going.

So I measured the engine one small piece at a time, fixed what I could, and moved to a newer QuickJS. The big numbers are how much faster each one is than before, working on a list of 500 records. The small ones compare it with goja:

<div class="stat-row"><div><strong>19x</strong><span>JSON.stringify</span><span class="versus">8x goja&rsquo;s speed</span></div><div><strong>4.2x</strong><span>JSON.parse</span><span class="versus">2.3x goja&rsquo;s speed</span></div><div><strong>6.3x</strong><span>passing a result to Go</span><span class="versus">1.9x goja&rsquo;s speed</span></div><div><strong>1.6 to 2.2x</strong><span>other JavaScript</span><span class="versus">1.1 to 3.6x goja&rsquo;s speed</span></div></div>

You don't have to change anything in your hooks to get this.

### JSON

This is the time for one call with 500 records, so shorter is better:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">QuickJS before</span>
    <span class="bar-key size">QuickJS now</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>JSON.parse</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>4.52 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 16.7%"></span><span>1.08 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 37.9%"></span><span>2.45 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>JSON.stringify</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>7.00 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 3.6%"></span><span>0.36 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 29.2%"></span><span>2.92 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Passing a result to Go</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>4.88 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 11.2%"></span><span>0.78 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 21.0%"></span><span>1.47 ms</span></div>
    </div>
  </div>
</figure>

"Passing a result to Go" is what happens when you hand an object to something like `e.json()`. It has to get from JavaScript to Go, and that used to take longer than parsing the JSON in the first place.

A single small record gains about as much. `JSON.stringify` takes 1 microsecond where it used to take 15, and goja takes 7.

### Other JavaScript

The rest of the language got faster too. Each kind of work has its own scale here, so compare the bars within a row. Shorter is better again:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">QuickJS before</span>
    <span class="bar-key size">QuickJS now</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>Function calls</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>8.27 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 32.1%"></span><span>3.79 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 59.5%"></span><span>7.03 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Create objects</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>1.63 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 35.0%"></span><span>0.82 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 63.2%"></span><span>1.48 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Read objects</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 60.3%"></span><span>0.17 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 29.1%"></span><span>0.08 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>0.20 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Loop over keys</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 47.7%"></span><span>1.89 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 21.3%"></span><span>0.85 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>2.78 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>filter, map, sort</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>0.53 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 33.2%"></span><span>0.25 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 59.7%"></span><span>0.45 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Build a string</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 70.0%"></span><span>2.17 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 35.0%"></span><span>1.09 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 39.3%"></span><span>1.22 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Split and replace text</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 32.1%"></span><span>0.90 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 19.9%"></span><span>0.56 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>1.96 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Integer loop</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 34.7%"></span><span>3.91 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 22.3%"></span><span>2.51 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>7.87 ms</span></div>
    </div>
  </div>
  <div class="bar-group"><span>Decimal loop</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 37.5%"></span><span>5.03 ms</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 19.6%"></span><span>2.64 ms</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>9.41 ms</span></div>
    </div>
  </div>
</figure>

goja used to be ahead on four of these: function calls, creating objects, `filter`/`map`/`sort`, and building strings. Now QuickJS is ahead on all nine, though building strings is close.

### Where the time was going

QuickJS is written in C, and PocketOne uses a version translated to Go so that builds don't need a C compiler. The translated engine is about 3 to 6 times slower than the C one in my tests, and I figured that was the reason.

It's only part of it. The same translated engine was already about twice as fast as goja at plain number loops. JSON was slow because it goes over every character and every property, and each of those small steps paid for the translation. Then our own code between Go and JavaScript added to it. To turn a database record into JSON text, it wrote the record as JSON, parsed that into JavaScript objects, and then wrote those out as JSON again.

### What changed

**JSON is now handled in Go.** When you call `JSON.parse` or `JSON.stringify` on plain data, PocketOne reads the values straight out of QuickJS's memory and does the work in ordinary Go code. The same goes for objects you pass to Go.

JSON has a lot of odd corners, so anything that isn't plain data still goes to QuickJS's own functions. That covers revivers, replacers, indentation, `toJSON`, getters and syntax errors. The tests run thousands of random documents both ways and check that the results match.

**QuickJS is newer.** Going from 0.13 to 0.16 of the Go translation made ordinary JavaScript 1.6 to 2.2 times as fast. That's all the work of the people who make it, so I can't take any credit for that part.

Getting it in took a detour, though. QuickJS and SQLite are both translated from C by the same project, and both use its Go version of the C standard library. Each one needs an exact version of that library, and a Go program can only hold one. The new QuickJS wanted a newer one than SQLite is tested with, and I didn't want to touch the thing that holds your data. So QuickJS now comes from [a small repo of its own](https://github.com/pocketonehq/quickjs), with its own copy of the library under a different name. SQLite stays exactly as it was.

### Compared with goja

Each row is one kind of work, and the line in the middle is goja's speed. Dots to the right of it are faster than goja:

<figure class="dot-chart">
  <figcaption>
    <span class="dot-key before">QuickJS before</span>
    <span class="dot-key after">QuickJS now</span>
    <span class="line-key">Same speed as goja</span>
  </figcaption>
  <div class="dot-row axis" aria-hidden="true"><span></span><div class="dot-track"><span class="tick" style="--x: 5.7%">¼x</span><span class="tick" style="--x: 23.4%">½x</span><span class="tick" style="--x: 41.1%">1x</span><span class="tick" style="--x: 58.9%">2x</span><span class="tick" style="--x: 76.6%">4x</span><span class="tick" style="--x: 94.3%">8x</span></div><span></span></div>
  <div class="dot-row" title="JSON.stringify: 0.42x before, 8.0x now"><span>JSON.stringify</span><div class="dot-track" style="--a: 18.8%; --b: 94.4%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>8.0x</span></div>
  <div class="dot-row" title="Decimal loop: 1.9x before, 3.6x now"><span>Decimal loop</span><div class="dot-track" style="--a: 57.1%; --b: 73.6%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>3.6x</span></div>
  <div class="dot-row" title="Split and replace text: 2.2x before, 3.5x now"><span>Split and replace text</span><div class="dot-track" style="--a: 61.1%; --b: 73.2%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>3.5x</span></div>
  <div class="dot-row" title="Loop over keys: 1.5x before, 3.3x now"><span>Loop over keys</span><div class="dot-track" style="--a: 51.0%; --b: 71.5%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>3.3x</span></div>
  <div class="dot-row" title="Integer loop: 2.0x before, 3.1x now"><span>Integer loop</span><div class="dot-track" style="--a: 59.0%; --b: 70.4%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>3.1x</span></div>
  <div class="dot-row" title="Read objects: 1.2x before, 2.4x now"><span>Read objects</span><div class="dot-track" style="--a: 45.0%; --b: 63.6%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>2.4x</span></div>
  <div class="dot-row" title="JSON.parse: 0.54x before, 2.3x now"><span>JSON.parse</span><div class="dot-track" style="--a: 25.5%; --b: 62.1%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>2.3x</span></div>
  <div class="dot-row" title="Pass a result to Go: 0.30x before, 1.9x now"><span>Pass a result to Go</span><div class="dot-track" style="--a: 10.4%; --b: 57.2%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.9x</span></div>
  <div class="dot-row" title="Function calls: 0.85x before, 1.9x now"><span>Function calls</span><div class="dot-track" style="--a: 37.0%; --b: 56.9%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.9x</span></div>
  <div class="dot-row" title="Create objects: 0.90x before, 1.8x now"><span>Create objects</span><div class="dot-track" style="--a: 38.5%; --b: 56.2%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.8x</span></div>
  <div class="dot-row" title="filter, map, sort: 0.85x before, 1.8x now"><span>filter, map, sort</span><div class="dot-track" style="--a: 37.1%; --b: 56.2%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.8x</span></div>
  <div class="dot-row" title="Build a string: 0.56x before, 1.1x now"><span>Build a string</span><div class="dot-track" style="--a: 26.4%; --b: 44.0%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.1x</span></div>
  <div class="dot-row" title="record.get(): 0.89x before, 1.1x now"><span>record.get()</span><div class="dot-track" style="--a: 38.3%; --b: 43.3%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>1.1x</span></div>
  <div class="dot-row" title="Call a Go function: 0.76x before, 0.90x now"><span>Call a Go function</span><div class="dot-track" style="--a: 34.0%; --b: 38.3%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>0.90x</span></div>
  <div class="dot-row" title="Stringify records: 0.24x before, 0.84x now"><span>Stringify records</span><div class="dot-track" style="--a: 4.4%; --b: 36.7%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>0.84x</span></div>
  <div class="dot-row" title="Pass text to Go: 0.65x before, 0.79x now"><span>Pass text to Go</span><div class="dot-track" style="--a: 30.3%; --b: 35.0%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>0.79x</span></div>
  <div class="dot-row" title="Read a Go object: 0.33x before, 0.41x now"><span>Read a Go object</span><div class="dot-track" style="--a: 12.6%; --b: 18.6%; --one: 41.1%"><i class="one"></i><i class="span"></i><i class="dot before"></i><i class="dot after"></i></div><span>0.41x</span></div>
  <details><summary>The numbers, in milliseconds</summary><table><thead><tr><th>500 records</th><th>QuickJS before</th><th>QuickJS now</th><th>goja</th></tr></thead><tbody><tr><td>JSON.stringify</td><td>7.00</td><td>0.36</td><td>2.92</td></tr><tr><td>Decimal loop</td><td>5.03</td><td>2.64</td><td>9.41</td></tr><tr><td>Split and replace text</td><td>0.90</td><td>0.56</td><td>1.96</td></tr><tr><td>Loop over keys</td><td>1.89</td><td>0.85</td><td>2.78</td></tr><tr><td>Integer loop</td><td>3.91</td><td>2.51</td><td>7.87</td></tr><tr><td>Read objects</td><td>0.17</td><td>0.08</td><td>0.20</td></tr><tr><td>JSON.parse</td><td>4.52</td><td>1.08</td><td>2.45</td></tr><tr><td>Pass a result to Go</td><td>4.88</td><td>0.78</td><td>1.47</td></tr><tr><td>Function calls</td><td>8.27</td><td>3.79</td><td>7.03</td></tr><tr><td>Create objects</td><td>1.63</td><td>0.82</td><td>1.48</td></tr><tr><td>filter, map, sort</td><td>0.53</td><td>0.25</td><td>0.45</td></tr><tr><td>Build a string</td><td>2.17</td><td>1.09</td><td>1.22</td></tr><tr><td>record.get()</td><td>0.62</td><td>0.51</td><td>0.55</td></tr><tr><td>Call a Go function</td><td>0.13</td><td>0.11</td><td>0.09</td></tr><tr><td>Stringify records</td><td>19.12</td><td>5.42</td><td>4.55</td></tr><tr><td>Pass text to Go</td><td>0.27</td><td>0.22</td><td>0.17</td></tr><tr><td>Read a Go object</td><td>1.12</td><td>0.89</td><td>0.37</td></tr></tbody></table></details>
</figure>

Before this, QuickJS was behind goja in 12 of the 17. Now it's behind in 4, and those are all about crossing between JavaScript and Go. The biggest one left is reading a Go object from JavaScript, like a parsed request body, where goja is still more than twice as fast. Each property you read is a trip into Go and back. I think that can be fixed the same way, by handing the whole thing over at once, but I haven't tried it yet.

### A whole request

Small pieces are nice, but a hook does several things in a row. This route parses 500 records, keeps the published ones, picks a few fields and sends them back as JSON:

```js
routerAdd("GET", "/list", (e) => {
  const rows = JSON.parse($app.store().get("text"))
  const out = rows
    .filter((r) => r.published)
    .map((r) => ({
      id: r.id,
      title: r.title.toUpperCase(),
      lang: r.meta.lang,
      views: r.views,
    }))
  return e.string(200, JSON.stringify(out))
})
```

These are requests per second, so longer is better:

<figure class="bar-chart">
  <figcaption>
    <span class="bar-key before">QuickJS before</span>
    <span class="bar-key size">QuickJS now</span>
    <span class="bar-key later">goja</span>
  </figcaption>
  <div class="bar-group"><span>1 client</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 20.5%"></span><span>201</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 70.0%"></span><span>686</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 45.3%"></span><span>444</span></div>
    </div>
  </div>
  <div class="bar-group"><span>50 clients</span>
    <div>
      <div class="bar-line before"><span class="bar" style="--w: 10.5%"></span><span>204</span></div>
      <div class="bar-line size"><span class="bar" style="--w: 36.6%"></span><span>713</span></div>
      <div class="bar-line later"><span class="bar" style="--w: 70.0%"></span><span>1,362</span></div>
    </div>
  </div>
</figure>

With one client it's 3.4 times as fast as before, and about 1.5 times as fast as goja. With 50 clients goja pulls ahead, because it keeps a pool of engines and spreads them over all the cores. PocketOne runs one engine per app, so one hook computes at a time. That's on purpose, since it's what lets your hooks share variables, and most hooks spend their time waiting and not computing.

A small hook won't change much. One that parses a tiny object and answers with another got about 13% faster, because most of its time goes to things other than JavaScript. goja is still well ahead on that one.

### How I measured

All of this ran on one M1 Max laptop. I took five rounds, switching between the engines each round, and used the middle result. The requests went straight to the router without a network in between, so treat the numbers as a comparison and not as what your server will do.

It ships in the next PocketOne alpha.
