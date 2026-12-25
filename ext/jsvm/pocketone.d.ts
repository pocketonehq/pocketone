// -------------------------------------------------------------------
// PocketOne (ext/jsvm): what this engine adds to PocketBase's JS API.
// Hand-written; internal/typegen appends it to the generated declarations.
// -------------------------------------------------------------------

/**
 * The arguments JS passes to Go function `F`: all of them, or all but the first when it is a `context.Context`
 * (the engine supplies that one).
 *
 * @group PocketOne
 */
type GoArgs<F> = F extends (ctx: infer C, ...rest: infer R) => any
  ? 0 extends 1 & C
    ? Parameters<F> // a first parameter typed any isn't a context
    : [C] extends [context.Context]
      ? [context.Context] extends [C]
        ? R | Parameters<F>
        : Parameters<F>
      : Parameters<F>
  : Parameters<F>;

/**
 * Every Go function and method has an `.async` twin: it runs off the app's JS loop and returns a promise, so the app
 * serves other requests while it waits.
 *
 * ```js
 * const post = await $app.findRecordById.async("posts", id)
 * await sleep.async(100)
 * ```
 *
 * A Go function whose first parameter is a `context.Context` gets one from the engine (pass the other arguments):
 * it is cancelled when the request or hook the call runs for is given up (its client left, `AwaitLimit` passed).
 * Pass a context of your own first (a `TimeoutContext`, a `CancelContext`) to stop the call when it ends: the
 * promise rejects with its cause at once and the Go function's context is cancelled.
 *
 * Only Go functions have it at runtime; on a JS function it's undefined.
 *
 * @group PocketOne
 */
interface Function {
  async<F extends (...args: any[]) => any>(this: F, ...args: GoArgs<F>): Promise<Awaited<ReturnType<F>>>;
}

interface CancelContext extends context.Context {} // merge
/**
 * A Go context.Context you cancel yourself: PocketBase's `TimeoutContext` without the deadline, for stopping work
 * for any other reason. Pass it where a context goes: `$app.withContext(ctx)`, or first to a Go function that takes
 * one (`fn.async(ctx, ...)` rejects as soon as it is cancelled). Give it a parent to end with that too, or make it the
 * parent of a `TimeoutContext` to stop at whichever comes first.
 *
 * ```js
 * const stop = new CancelContext()
 * const ctx = new TimeoutContext(60, stop) // a minute, or until stop.cancel()
 * try {
 *   const reply = await $llm.text.completeAsync({ model, prompt, context: ctx })
 * } finally {
 *   ctx.cancel()
 * }
 * // elsewhere: stop.cancel("the user pressed stop")
 * ```
 *
 * @group PocketOne
 */
declare class CancelContext implements context.Context {
  constructor(parentCtx?: context.Context)

  /** Cancels the context; `reason` becomes its cause ("context canceled: <reason>"). Later calls do nothing. */
  cancel(reason?: string): void
}

/**
 * Runs `callback(...args)` once after `ms` milliseconds (at least 1), as its own task. A timer set while a request is
 * served is cleared once the request is answered or its client goes away; one set at the top of a file runs until
 * cleared. Returns the id for `clearTimeout`.
 *
 * ```js
 * const word = await new Promise((resolve) => setTimeout(resolve, 500, "later"))
 * ```
 *
 * @group PocketOne
 */
declare function setTimeout<A extends any[]>(callback: (...args: A) => void, ms?: number, ...args: A): number;

/**
 * Runs `callback(...args)` every `ms` milliseconds (at least 1); the next run is timed from the end of the last one.
 * Cleared like `setTimeout`. Returns the id for `clearInterval`.
 *
 * @group PocketOne
 */
declare function setInterval<A extends any[]>(callback: (...args: A) => void, ms?: number, ...args: A): number;

/** Cancels a `setTimeout` (an unknown id does nothing). @group PocketOne */
declare function clearTimeout(id: number | undefined | null): void;

/** Cancels a `setInterval` (an unknown id does nothing). @group PocketOne */
declare function clearInterval(id: number | undefined | null): void;

/** Runs `callback` after the current task, before any timer. @group PocketOne */
declare function queueMicrotask(callback: () => void): void;

/** @group PocketOne */
interface ImportMeta {
  /** The module's file URL, `file:///.../pb_hooks/main.pb.mts`. */
  url: string;
  /** The module's file path. */
  filename: string;
  /** The module's folder. */
  dirname: string;
}

/** @group PocketOne */
interface Console {
  log(...data: any[]): void;
  error(...data: any[]): void;
  warn(...data: any[]): void;
  info(...data: any[]): void;
  debug(...data: any[]): void;
  trace(...data: any[]): void;
}
/** Writes to the app's log. @group PocketOne */
declare var console: Console;

/**
 * Loads a CommonJS module (`.js`, `.cjs`, `.cts`, `.json`, a `node_modules` package) or an ES module without top-level
 * await (`.mjs`, `.ts`, `.mts`), relative to the calling file. A module loads once per app.
 *
 * @group PocketOne
 */
declare function require(id: string): any;

/** Inside a CommonJS module: the module. @group PocketOne */
declare var module: { exports: any; id: string; filename: string; loaded: boolean };
/** Inside a CommonJS module: `module.exports`. @group PocketOne */
declare var exports: any;
/** Inside a CommonJS module: its file path. @group PocketOne */
declare var __filename: string;
/** Inside a CommonJS module: its folder. @group PocketOne */
declare var __dirname: string;

/** @group PocketOne */
declare var process: {
  env: { [key: string]: string | undefined };
  argv: string[];
  platform: string;
};

/**
 * A Node-style Buffer: bytes with utf8, base64, base64url, hex and latin1 conversions, and numbers read and written
 * at an offset.
 *
 * @group PocketOne
 */
declare class Buffer extends Uint8Array {
  static from(value: string, encoding?: BufferEncoding): Buffer;
  static from(value: ArrayBuffer | ArrayLike<number> | Iterable<number>): Buffer;
  static alloc(size: number, fill?: number | string, encoding?: BufferEncoding): Buffer;
  static isBuffer(value: any): value is Buffer;
  static byteLength(value: string, encoding?: BufferEncoding): number;
  static concat(list: ArrayLike<Uint8Array>, totalLength?: number): Buffer;
  equals(other: Uint8Array): boolean;
  /** Writes text at offset and returns how many bytes it wrote. */
  write(text: string, offset?: number, length?: number, encoding?: BufferEncoding): number;
  readInt8(offset?: number): number;
  writeInt8(value: number, offset?: number): number;
  readUInt8(offset?: number): number;
  writeUInt8(value: number, offset?: number): number;
  readInt16BE(offset?: number): number;
  writeInt16BE(value: number, offset?: number): number;
  readInt16LE(offset?: number): number;
  writeInt16LE(value: number, offset?: number): number;
  readUInt16BE(offset?: number): number;
  writeUInt16BE(value: number, offset?: number): number;
  readUInt16LE(offset?: number): number;
  writeUInt16LE(value: number, offset?: number): number;
  readInt32BE(offset?: number): number;
  writeInt32BE(value: number, offset?: number): number;
  readInt32LE(offset?: number): number;
  writeInt32LE(value: number, offset?: number): number;
  readUInt32BE(offset?: number): number;
  writeUInt32BE(value: number, offset?: number): number;
  readUInt32LE(offset?: number): number;
  writeUInt32LE(value: number, offset?: number): number;
  readFloatBE(offset?: number): number;
  writeFloatBE(value: number, offset?: number): number;
  readFloatLE(offset?: number): number;
  writeFloatLE(value: number, offset?: number): number;
  readDoubleBE(offset?: number): number;
  writeDoubleBE(value: number, offset?: number): number;
  readDoubleLE(offset?: number): number;
  writeDoubleLE(value: number, offset?: number): number;
  readBigInt64BE(offset?: number): bigint;
  writeBigInt64BE(value: bigint, offset?: number): number;
  readBigInt64LE(offset?: number): bigint;
  writeBigInt64LE(value: bigint, offset?: number): number;
  readBigUInt64BE(offset?: number): bigint;
  writeBigUInt64BE(value: bigint, offset?: number): number;
  readBigUInt64LE(offset?: number): bigint;
  writeBigUInt64LE(value: bigint, offset?: number): number;
  readIntBE(offset: number, byteLength: number): number;
  writeIntBE(value: number, offset: number, byteLength: number): number;
  readIntLE(offset: number, byteLength: number): number;
  writeIntLE(value: number, offset: number, byteLength: number): number;
  readUIntBE(offset: number, byteLength: number): number;
  writeUIntBE(value: number, offset: number, byteLength: number): number;
  readUIntLE(offset: number, byteLength: number): number;
  writeUIntLE(value: number, offset: number, byteLength: number): number;
  toString(encoding?: BufferEncoding, start?: number, end?: number): string;
  toJSON(): { type: "Buffer"; data: number[] };
}
/**
 * What a failed Go call ($app.findRecordById, $http.send, ...) throws: value is the Go error.
 *
 * @group PocketOne
 */
declare class GoError extends Error {
  value: any;
}
/** @group PocketOne */
type BufferEncoding = "utf8" | "utf-8" | "base64" | "base64url" | "hex" | "latin1" | "binary";
