// What a message carries. Under Node this writes the expected output: node cases.cjs > cases.golden
const print = globalThis.__print ?? console.log
const inspect = (v) => require("node:util").inspect(v, { depth: 9, breakLength: Infinity })
const channel = new MessageChannel()
const waiting = []
channel.port2.onmessage = (e) => waiting.shift()?.(e)
channel.port2.onmessageerror = (e) => waiting.shift()?.(e)
const post = (v, t) => new Promise((resolve, reject) => { waiting.push(resolve); try { channel.port1.postMessage(v, t) } catch (e) { waiting.pop(); reject(e) } })
globalThis.__finished = (async () => {
	const show = async (name, v, t) => {
		try { const { data } = await post(v, t); print(name + " " + inspect(data)) } catch (e) { print(name + " " + e.name) }
	}
	await show("primitives", [undefined, null, true, 1, -0, 1.5, NaN, "é€😀", 12345678901234567890n, -5n])
	await show("object", { a: 1, b: { c: [1, , 3] }, "10": "x", toJSON: 5 })
	const self = { name: "loop" }; self.self = self; self.list = [self]
	const looped = (await post(self)).data
	print("cycle " + (looped.self === looped && looped.list[0] === looped))
	const twice = { x: 1 }, both = (await post([twice, twice])).data
	print("shared " + (both[0] === both[1]))
	await show("map", new Map([["k", { v: 1 }], [{ o: 1 }, new Set([1, "2"])]]))
	await show("dates", [new Date(5), new Date(NaN), /a\/b/gi, Object(1), Object("s"), Object(true), Object(5n)])
	await show("binary", [new Uint8Array([1, 2, 3]).subarray(1), new Float64Array([1.5]), new BigInt64Array([-1n]), new DataView(new ArrayBuffer(4), 1, 2), new ArrayBuffer(2), new Uint8ClampedArray([300])])
	const b = new Uint8Array([1, 2, 3, 4]), views = (await post([b, b.subarray(1, 3)])).data
	print("one buffer " + (views[0].buffer === views[1].buffer))
	const errors = (await post([new RangeError("r", { cause: { why: 1 } }), Object.assign(new Error("e"), { name: "Custom", extra: 1 }), new DOMException("d", "AbortError")])).data
	print("errors " + errors.map((e) => [e.name, e.message, e.cause?.why, e.extra, e instanceof Error, e.constructor.name, e.stack.length > 0]).join(" | "))
	class Point { constructor() { this.x = 1 } get y() { return 2 } }
	await show("instance", new Point())
	await show("getter", { get z() { return 3 } })
	await show("null prototype", Object.assign(Object.create(null), { a: 1 }))
	await show("symbol keys", { [Symbol("s")]: 1, a: 1 })
	await show("array with a name", Object.assign([1], { name: "n" }))
	await show("function", { f() {} })
	await show("symbol", Symbol("s"))
	await show("proto key", JSON.parse('{"__proto__": 1, "a": 2}'))
	const blob = (await post(new Blob(["héllo"], { type: "text/plain" }))).data
	print("blob " + blob.size + " " + blob.type + " " + await blob.text())
	const moved = new Uint8Array([7, 8])
	const got = (await post({ moved }, [moved.buffer])).data
	print("transferred " + moved.byteLength + " " + inspect(got.moved))
	for (const [name, v, t] of [["not transferable", 1, [{}]], ["same port", 1, [channel.port1]], ["port outside the list", new MessageChannel().port1, []]]) {
		try { channel.port1.postMessage(v, t); print(name + " sent") } catch (e) { print(name + " " + e.name) }
	}
	const inner = new MessageChannel()
	const e = await post("port", [inner.port2])
	print("ports " + e.ports.length + " " + (e.ports[0] instanceof MessagePort) + " " + (e.ports[0] === inner.port2) + " " + e.data)
	const answered = new Promise((r) => (inner.port1.onmessage = (m) => r(m.data)))
	e.ports[0].onmessage = (m) => e.ports[0].postMessage("got " + m.data)
	inner.port1.postMessage("ping")
	print(await answered)
	const order = []
	const quiet = new MessageChannel()
	quiet.port2.addEventListener("message", (m) => order.push(m.data))
	quiet.port1.postMessage(1); quiet.port1.postMessage(2)
	await new Promise((r) => setTimeout(r, 20))
	print("before start " + order.join())
	quiet.port2.start()
	await new Promise((r) => setTimeout(r, 20))
	quiet.port1.postMessage(3)
	quiet.port1.close()
	await new Promise((r) => setTimeout(r, 20))
	quiet.port2.postMessage("nobody")
	print("after start " + order.join())
	inner.port1.close(); channel.port1.close()
})()
