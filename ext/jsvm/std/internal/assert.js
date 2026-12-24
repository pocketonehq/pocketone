"use strict"
module.exports = (ok, message) => { if (!ok) throw new Error("Internal error" + (message ? ": " + message : "")) }
