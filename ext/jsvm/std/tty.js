const { unavailable } = require("internal/stub")
module.exports = { isatty: () => false, ReadStream: unavailable("tty.ReadStream"), WriteStream: unavailable("tty.WriteStream") }
