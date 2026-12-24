// Writes cases.golden: node golden.cjs. The .wasm files are the .wat files through wabt's wat2wasm.
const lines = [], log = console.log
console.log = (...a) => lines.push(a.join(" "))
require("./cases.cjs")
__finished.then(() => require("fs").writeFileSync(__dirname + "/cases.golden", lines.join("\n") + "\n"), (e) => { log(e); process.exit(1) })
