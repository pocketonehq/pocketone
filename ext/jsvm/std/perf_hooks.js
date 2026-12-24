const { performance } = require("internal/misc")
module.exports = { performance, constants: {}, PerformanceObserver: require("internal/stub").unavailable("perf_hooks.PerformanceObserver") }
