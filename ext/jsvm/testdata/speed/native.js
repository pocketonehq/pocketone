// Times cases.js on native QuickJS, as a yardstick: qjs --script native.js [rounds]
// Prints Go benchmark lines, so benchstat reads them next to BenchmarkSpeed's.
import * as std from "std"
std.loadScript(scriptArgs[0].replace(/native\.js$/, "cases.js"))
const rounds = Number(scriptArgs[1] || 5)
for (let r = 0; r < rounds; r++) {
	for (const name of Object.keys(CASES)) {
		for (const n of [1, 500]) {
			__prepare(name, n)
			let k = 1, ms = 0
			for (;;) {
				const t = performance.now()
				__loop(k)
				ms = performance.now() - t
				if (ms >= 60) break
				k = Math.max(k + 1, Math.ceil(k * Math.min(100, 70 / Math.max(ms, 0.01))))
			}
			console.log(`BenchmarkSpeed/${name}/n=${n} ${k} ${(ms * 1e6 / k).toFixed(1)} ns/op`)
		}
	}
}
