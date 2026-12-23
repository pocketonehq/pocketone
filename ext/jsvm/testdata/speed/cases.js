// The pieces of JavaScript that BenchmarkSpeed times. The same file runs on ext/jsvm, on goja and on native qjs
// (native.js), so it uses nothing but the language. Each case is setup(n) -> run(): only run() is timed.
var makeRecord = function (i) {
	return {
		id: "rec" + (100000000000 + i), collectionId: "pbc_1125843985", collectionName: "posts",
		created: "2026-12-22 10:15:30.123Z", updated: "2026-12-22 10:15:30.123Z",
		title: "Post number " + i, body: "Some text with a \"quote\", a line\nbreak and an accent: caf\u00e9.",
		views: i * 7, score: i / 8 + 0.1, published: i % 2 === 0, author: null,
		tags: ["news", "go", "js"], meta: { lang: "en", words: 120 + i, geo: { lat: 39.5 + i / 100, lon: -119.8 } },
	}
}
var makeRecords = function (n) {
	var out = []
	for (var i = 0; i < n; i++) out.push(makeRecord(i))
	return out
}
var CASES = {
	"json-parse": function (n) {
		const text = JSON.stringify(makeRecords(n))
		return () => JSON.parse(text).length
	},
	"json-stringify": function (n) {
		const data = makeRecords(n)
		return () => JSON.stringify(data).length
	},
	"object-build": function (n) {
		return () => makeRecords(n).length
	},
	"object-walk": function (n) {
		const data = makeRecords(n)
		return () => {
			let s = 0
			for (const r of data) s += r.views + r.title.length + r.meta.geo.lat + r.tags.length
			return s
		}
	},
	"object-keys": function (n) {
		const data = makeRecords(n)
		return () => {
			let s = 0
			for (const r of data) for (const k in r) if (r[k] !== null) s++
			return s
		}
	},
	"array-methods": function (n) {
		const data = makeRecords(n)
		return () => data.filter((r) => r.published).map((r) => ({ id: r.id, views: r.views }))
			.sort((a, b) => b.views - a.views).reduce((s, r) => s + r.views, 0)
	},
	"string-build": function (n) {
		return () => {
			let s = ""
			for (let i = 0; i < n * 10; i++) s += "item " + i + ","
			return s.length
		}
	},
	"string-methods": function (n) {
		const text = makeRecords(n).map((r) => r.title + ":" + r.body).join(";")
		return () => text.split(";").map((s) => s.trim().toUpperCase().replace("POST", "x").slice(2)).join("").length
	},
	"number-int": function (n) {
		return () => {
			let s = 0
			for (let i = 0; i < n * 100; i++) s = (s + i * 3) & 0xffffff
			return s
		}
	},
	"number-float": function (n) {
		return () => {
			let s = 0.5
			for (let i = 0; i < n * 100; i++) s = s * 0.999 + i * 0.25
			return s
		}
	},
	"function-calls": function (n) {
		const add = (a, b) => a + b
		return () => {
			let s = 0
			for (let i = 0; i < n * 100; i++) s = add(s, i)
			return s
		}
	},
}
var __run
var __prepare = function (name, n) { __run = CASES[name](n) }
var __loop = function (k) { for (let i = 0; i < k; i++) __run() }
