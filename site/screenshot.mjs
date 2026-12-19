#!/usr/bin/env node
// Takes a docs screenshot as a lossless WebP, the only format site/sync accepts (site/screenshots.json).
//
// It starts a headless Chrome of its own (a fresh profile, deleted afterwards), sizes the page, runs the steps, captures
// a PNG over the DevTools protocol and encodes it with `cwebp -lossless`. Never save a screenshot from a browser pane or
// an agent's screenshot tool: those come back as scaled-down JPEGs.
//
//   node site/screenshot.mjs --out 'site/pb_pages/(main)/docs/screenshots/starter-mvp.webp' --url http://127.0.0.1:8090/
//   node site/screenshot.mjs --out x.webp --url http://127.0.0.1:8090/_/ --steps steps.json
//
// Options: --width 1280 --height 800 (CSS pixels), --scale 1 (device pixel ratio), --mobile (touch, mobile viewport),
// --dark (prefers-color-scheme: dark; light by default), --steps <file.json>, --keep-png (also write the .png beside it).
// Steps run in order after the page loads, each one object:
//   {"goto": "http://..."}                    load a URL and wait for it
//   {"fill": "css selector", "value": "..."}  type into a field (fires input and change)
//   {"click": "css selector"}                 click the first match
//   {"clickText": "Logs"}                     click the innermost visible element whose text is exactly this
//   {"waitFor": "css selector"}               wait (up to 15 s) until it exists
//   {"eval": "js expression"}                 run in the page (awaited; a returned value is printed)
//   {"sleep": 500}                            wait, in ms
// Needs Google Chrome (or CHROME=/path/to/chrome) and cwebp (brew install webp).

import { spawn, execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, rmSync, existsSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { parseArgs } from "node:util";

const { values: o } = parseArgs({
  options: {
    url: { type: "string" },
    out: { type: "string" },
    width: { type: "string", default: "1280" },
    height: { type: "string", default: "800" },
    scale: { type: "string", default: "1" },
    mobile: { type: "boolean", default: false },
    dark: { type: "boolean", default: false },
    steps: { type: "string" },
    "keep-png": { type: "boolean", default: false },
  },
});
if (!o.url || !o.out || !o.out.endsWith(".webp")) {
  console.error("usage: node site/screenshot.mjs --url <url> --out <file.webp> [--steps steps.json] (see the top of this file)");
  process.exit(2);
}
const steps = o.steps ? JSON.parse(readFileSync(o.steps, "utf8")) : [];
const chrome = process.env.CHROME || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const log = (...a) => console.log(new Date().toTimeString().slice(0, 8), ...a);

const profile = mkdtempSync(join(tmpdir(), "p1-shot-"));
log("chrome: starting headless");
const proc = spawn(chrome, ["--headless=new", "--remote-debugging-port=0", `--user-data-dir=${profile}`,
  "--no-first-run", "--no-default-browser-check", "--hide-scrollbars", "--force-color-profile=srgb", "about:blank"],
  { stdio: ["ignore", "ignore", "pipe"] });
let stderr = "";
proc.stderr.on("data", (d) => (stderr += d));
// Stops Chrome, waits for it to exit (it writes its profile until then), and deletes the profile.
const stop = async () => {
  if (proc.exitCode === null && proc.signalCode === null) {
    const exited = new Promise((r) => proc.once("exit", r));
    proc.kill();
    await Promise.race([exited, new Promise((r) => setTimeout(r, 5000))]);
  }
  rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
};
const fail = async (msg) => { console.error("error: " + msg); await stop(); process.exit(1); };
setTimeout(() => fail("gave up after 120 s"), 120_000).unref();

const wsUrl = await new Promise((resolve, reject) => {
  const t = setInterval(() => {
    const m = stderr.match(/DevTools listening on (ws:\/\/\S+)/);
    if (m) { clearInterval(t); resolve(m[1]); }
  }, 100);
  setTimeout(() => { clearInterval(t); reject(new Error("chrome did not start in 15 s:\n" + stderr)); }, 15_000);
}).catch((e) => fail(e.message));

const port = new URL(wsUrl).port;
const target = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: "PUT" })).json();
const ws = new WebSocket(target.webSocketDebuggerUrl);
await new Promise((r, j) => { ws.onopen = r; ws.onerror = j; });
let id = 0;
const pending = new Map();
const listeners = [];
ws.onmessage = (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id && pending.has(m.id)) {
    const { resolve, reject } = pending.get(m.id);
    pending.delete(m.id);
    m.error ? reject(new Error(JSON.stringify(m.error))) : resolve(m.result);
  } else if (m.method) listeners.forEach((l) => l(m));
};
const send = (method, params = {}) => new Promise((resolve, reject) => {
  pending.set(++id, { resolve, reject });
  ws.send(JSON.stringify({ id, method, params }));
});
const once = (method, ms = 30_000) => new Promise((resolve, reject) => {
  const l = (m) => { if (m.method === method) { listeners.splice(listeners.indexOf(l), 1); resolve(m.params); } };
  listeners.push(l);
  setTimeout(() => reject(new Error(`no ${method} in ${ms} ms`)), ms);
});
const evaluate = async (expression) => {
  const r = await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description || r.exceptionDetails.text);
  return r.result.value;
};
const settle = async () => {
  // Fonts loaded and two animation frames, so the capture shows the finished layout.
  await evaluate("document.fonts.ready.then(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))");
  await new Promise((r) => setTimeout(r, 400));
};
const goto = async (url) => {
  const loaded = once("Page.loadEventFired");
  await send("Page.navigate", { url });
  await loaded;
  await settle();
};

try {
  const width = Number(o.width), height = Number(o.height), deviceScaleFactor = Number(o.scale);
  await send("Page.enable");
  await send("Runtime.enable");
  await send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor, mobile: o.mobile });
  if (o.mobile) await send("Emulation.setTouchEmulationEnabled", { enabled: true, maxTouchPoints: 5 });
  await send("Emulation.setEmulatedMedia", { features: [{ name: "prefers-color-scheme", value: o.dark ? "dark" : "light" }] });
  log("load", o.url);
  await goto(o.url);
  for (const s of steps) {
    log("step", JSON.stringify(s));
    if (s.goto) await goto(s.goto);
    else if (s.fill) await evaluate(`(() => { const e = document.querySelector(${JSON.stringify(s.fill)}); if (!e) throw new Error("no " + ${JSON.stringify(s.fill)});
      e.focus(); e.value = ${JSON.stringify(s.value ?? "")}; e.dispatchEvent(new Event("input", {bubbles: true})); e.dispatchEvent(new Event("change", {bubbles: true})); })()`);
    else if (s.click) await evaluate(`(() => { const e = document.querySelector(${JSON.stringify(s.click)}); if (!e) throw new Error("no " + ${JSON.stringify(s.click)}); e.click(); })()`);
    else if (s.clickText) await evaluate(`(() => { const want = ${JSON.stringify(s.clickText)};
      const all = [...document.querySelectorAll("body *")].filter(e => e.offsetParent !== null && e.textContent.trim() === want);
      const e = all.find(a => !all.some(b => b !== a && a.contains(b)));
      if (!e) throw new Error("no element with text " + want); e.click(); })()`);
    else if (s.waitFor) await evaluate(`new Promise((res, rej) => { const t0 = Date.now(); const t = setInterval(() => {
      if (document.querySelector(${JSON.stringify(s.waitFor)})) { clearInterval(t); res(); }
      else if (Date.now() - t0 > 15000) { clearInterval(t); rej(new Error("timed out waiting for " + ${JSON.stringify(s.waitFor)})); } }, 100); })`);
    else if (s.eval) { const v = await evaluate(s.eval); if (v !== undefined) log("eval:", JSON.stringify(v)); }
    else if (s.sleep) await new Promise((r) => setTimeout(r, s.sleep));
    else throw new Error("unknown step " + JSON.stringify(s));
    await settle();
  }
  const { data } = await send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
  const png = o.out.replace(/\.webp$/, ".png");
  writeFileSync(png, Buffer.from(data, "base64"));
  log("cwebp -lossless", o.out);
  execFileSync("cwebp", ["-quiet", "-lossless", "-z", "9", "-metadata", "none", png, "-o", o.out], { stdio: "inherit" });
  if (!o["keep-png"]) rmSync(png);
  log("wrote", o.out);
} catch (e) {
  await fail(e.message);
}
ws.close();
await stop();
process.exit(0);
