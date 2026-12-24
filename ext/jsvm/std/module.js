"use strict"
const { URL, fileURLToPath } = require("internal/url")
const names = native("builtins"), isBuiltin = native("isBuiltin")

function createRequire(file) {
	file = file instanceof URL || String(file).startsWith("file:") ? fileURLToPath(file) : String(file)
	const path = require("path")
	if (!path.isAbsolute(file)) throw Object.assign(new TypeError("The argument 'filename' must be a file URL or an absolute path"), { code: "ERR_INVALID_ARG_VALUE" })
	return __makeRequire(/[\\/]$/.test(file) ? file : path.dirname(file))
}

module.exports = { createRequire, builtinModules: names(), isBuiltin: (name) => isBuiltin(String(name)) }
