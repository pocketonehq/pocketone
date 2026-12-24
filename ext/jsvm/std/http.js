// Node's http: its client. A server is PocketBase's job: routerAdd.
"use strict"
const http = require("internal/http")
const { unavailable } = require("internal/stub")
let { globalAgent } = http
module.exports = {
	METHODS: http.METHODS, STATUS_CODES: http.STATUS_CODES, maxHeaderSize: 16384,
	validateHeaderName: http.validateHeaderName, validateHeaderValue: http.validateHeaderValue, setMaxIdleHTTPParsers() {},
	Agent: http.Agent, ClientRequest: http.ClientRequest, IncomingMessage: http.IncomingMessage, OutgoingMessage: http.OutgoingMessage,
	...http.client(() => globalAgent),
	get WebSocket() { return globalThis.WebSocket }, get MessageEvent() { return globalThis.MessageEvent }, get CloseEvent() { return globalThis.CloseEvent },
	get globalAgent() { return globalAgent }, set globalAgent(agent) { globalAgent = agent },
}
for (const name of ["createServer", "Server", "ServerResponse"]) module.exports[name] = unavailable("http." + name)
