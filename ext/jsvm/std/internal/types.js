"use strict"
const brand = (get) => (v) => { try { get.call(v); return true } catch { return false } }
const getter = (C, k) => Object.getOwnPropertyDescriptor(C.prototype, k).get
const typedName = getter(Object.getPrototypeOf(Uint8Array), Symbol.toStringTag)
const tagged = (name) => (v) => v !== null && typeof v === "object" && Object.prototype.toString.call(v) === "[object " + name + "]"
const isObject = (v) => v !== null && typeof v === "object"
const boxed = { isNumberObject: Number, isStringObject: String, isBooleanObject: Boolean, isBigIntObject: BigInt, isSymbolObject: Symbol }
const AsyncFunction = (async () => {}).constructor, GeneratorFunction = (function* () {}).constructor, AsyncGeneratorFunction = (async function* () {}).constructor

const types = module.exports = {
	isDate: brand(Date.prototype.getTime),
	isRegExp: (v) => v instanceof RegExp || tagged("RegExp")(v),
	isMap: brand(getter(Map, "size")),
	isSet: brand(getter(Set, "size")),
	isWeakMap: brand(function () { WeakMap.prototype.has.call(this, {}) }),
	isWeakSet: brand(function () { WeakSet.prototype.has.call(this, {}) }),
	isPromise: (v) => v instanceof Promise,
	isProxy: () => false, // JS can't tell
	isExternal: () => false,
	isModuleNamespaceObject: tagged("Module"),
	isNativeError: (v) => v instanceof Error,
	isArrayBuffer: brand(getter(ArrayBuffer, "byteLength")),
	isSharedArrayBuffer: typeof SharedArrayBuffer === "function" ? brand(getter(SharedArrayBuffer, "byteLength")) : () => false,
	isAnyArrayBuffer: (v) => types.isArrayBuffer(v) || types.isSharedArrayBuffer(v),
	isArrayBufferView: (v) => ArrayBuffer.isView(v),
	isDataView: (v) => ArrayBuffer.isView(v) && !types.isTypedArray(v),
	isTypedArray: (v) => isObject(v) && typedName.call(v) !== undefined,
	isAsyncFunction: (v) => v instanceof AsyncFunction || v instanceof AsyncGeneratorFunction,
	isGeneratorFunction: (v) => v instanceof GeneratorFunction || v instanceof AsyncGeneratorFunction,
	isGeneratorObject: tagged("Generator"),
	isMapIterator: tagged("Map Iterator"),
	isSetIterator: tagged("Set Iterator"),
	isArgumentsObject: tagged("Arguments"),
	isBoxedPrimitive: (v) => isObject(v) && Object.keys(boxed).some((k) => types[k](v)),
}
for (const [k, C] of Object.entries(boxed)) types[k] = (v) => isObject(v) && brand(C.prototype.valueOf)(v)
for (const n of ["Uint8", "Uint8Clamped", "Uint16", "Uint32", "Int8", "Int16", "Int32", "Float32", "Float64", "BigInt64", "BigUint64"]) {
	types["is" + n + "Array"] = (v) => isObject(v) && typedName.call(v) === n + "Array"
}
