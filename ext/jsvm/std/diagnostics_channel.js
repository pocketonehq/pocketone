"use strict"
class Channel {
	#subscribers = []
	constructor(name) { this.name = name }
	get hasSubscribers() { return this.#subscribers.length > 0 }
	subscribe(f) { this.#subscribers = [...this.#subscribers, f] }
	unsubscribe(f) {
		const n = this.#subscribers.length
		this.#subscribers = this.#subscribers.filter((x) => x !== f)
		return this.#subscribers.length < n
	}
	publish(message) {
		for (const f of this.#subscribers) {
			try { f(message, this.name) } catch (e) { console.error("diagnostics_channel subscriber failed:", String(e)) }
		}
	}
}
const channels = new Map()
const channel = (name) => {
	if (!channels.has(name)) channels.set(name, new Channel(name))
	return channels.get(name)
}
module.exports = {
	Channel, channel, hasSubscribers: (name) => channels.get(name)?.hasSubscribers ?? false,
	subscribe: (name, f) => channel(name).subscribe(f), unsubscribe: (name, f) => channel(name).unsubscribe(f),
	tracingChannel: require("internal/stub").unavailable("diagnostics_channel.tracingChannel"),
}
