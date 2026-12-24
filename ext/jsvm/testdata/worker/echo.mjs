self.onmessage = (e) => {
	const { data, ports } = e
	if (data?.cmd === "throw") throw new RangeError("thrown in the worker")
	if (data?.cmd === "reject") return Promise.reject(new TypeError("rejected in the worker"))
	if (data?.cmd === "later") return void setTimeout(() => { throw new Error("thrown by a timer") }, 1)
	if (data?.cmd === "spin") for (;;);
	if (data?.cmd === "fill") { const a = []; for (;;) a.push(new Array(1000).fill({})) }
	if (data?.cmd === "hold") { globalThis.held = new Uint8Array(data.n).fill(1); return self.postMessage(data.n) }
	if (data?.cmd === "close") { self.postMessage("last"); self.close(); return self.postMessage("after close, same task") }
	if (data?.cmd === "eval") return self.postMessage((0, eval)(data.code))
	if (data?.cmd === "ports") { for (const p of ports) { p.onmessage = (m) => { p.postMessage("worker got " + m.data); p.close() } } return }
	if (data?.module) return self.postMessage(new WebAssembly.Instance(data.module, { env: { f() {} } }).exports.sum(10))
	self.postMessage(data)
}
