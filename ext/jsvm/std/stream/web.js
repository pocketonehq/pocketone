"use strict"
const { isReadableStream, isWritableStream, ...web } = require("internal/webstreams")
module.exports = { ...web, get CompressionStream() { return require("zlib").CompressionStream }, get DecompressionStream() { return require("zlib").DecompressionStream } }
