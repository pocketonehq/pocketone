const { setImmediate, clearImmediate } = require("internal/misc")
module.exports = {
	setTimeout, clearTimeout, setInterval, clearInterval, setImmediate, clearImmediate,
	get promises() { return require("timers/promises") },
}
