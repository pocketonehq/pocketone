// Node's https: its client.
"use strict"
const http = require("internal/http")
const { unavailable } = require("internal/stub")
class Agent extends http.Agent {
	constructor(options) {
		super(options)
		this.defaultPort = 443
		this.protocol = "https:"
	}
}
let globalAgent = new Agent({ keepAlive: true, scheduling: "lifo", timeout: 5000 })
module.exports = {
	Agent, ...http.client(() => globalAgent),
	get globalAgent() { return globalAgent }, set globalAgent(agent) { globalAgent = agent },
}
for (const name of ["createServer", "Server"]) module.exports[name] = unavailable("https." + name)
