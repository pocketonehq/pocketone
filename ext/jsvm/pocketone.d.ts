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
  /** The URL `import(spec)` would load from this module. */
  resolve(spec: string): string;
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
  /** `darwin`, `linux`, `win32`, ... */
  platform: string;
  arch: string;
  version: string;
  versions: { [name: string]: string | undefined };
  pid: number;
  cwd(): string;
  uptime(): number;
  hrtime: { (since?: [number, number]): [number, number]; bigint(): bigint };
  memoryUsage(): { rss: number; heapTotal: number; heapUsed: number; external: number; arrayBuffers: number };
  nextTick<A extends any[]>(callback: (...args: A) => void, ...args: A): void;
};

/** @group PocketOne */
type BufferEncoding = "ascii" | "utf8" | "utf-8" | "utf16le" | "utf-16le" | "ucs2" | "ucs-2" | "base64" | "base64url" | "latin1" | "binary" | "hex";

/** @group PocketOne */
interface Buffer extends Uint8Array {
  toString(encoding?: BufferEncoding, start?: number, end?: number): string;
  toJSON(): { type: "Buffer"; data: number[] };
  equals(other: Uint8Array): boolean;
  compare(target: Uint8Array, targetStart?: number, targetEnd?: number, sourceStart?: number, sourceEnd?: number): -1 | 0 | 1;
  copy(target: Uint8Array, targetStart?: number, sourceStart?: number, sourceEnd?: number): number;
  subarray(start?: number, end?: number): this;
  slice(start?: number, end?: number): Buffer & { readonly buffer: ArrayBuffer };
  write(text: string, encoding?: BufferEncoding): number;
  write(text: string, offset: number, encoding?: BufferEncoding): number;
  write(text: string, offset: number, length: number, encoding?: BufferEncoding): number;
  fill(value: string | Uint8Array | number, offset?: number, end?: number, encoding?: BufferEncoding): this;
  fill(value: string | Uint8Array | number, encoding?: BufferEncoding): this;
  indexOf(value: string | number | Uint8Array, byteOffset?: number, encoding?: BufferEncoding): number;
  lastIndexOf(value: string | number | Uint8Array, byteOffset?: number, encoding?: BufferEncoding): number;
  includes(value: string | number | Uint8Array, byteOffset?: number, encoding?: BufferEncoding): boolean;
  swap16(): Buffer;
  swap32(): Buffer;
  swap64(): Buffer;
  readInt8(offset?: number): number;
  writeInt8(value: number, offset?: number): number;
  readUInt8(offset?: number): number;
  writeUInt8(value: number, offset?: number): number;
  readInt16LE(offset?: number): number;
  writeInt16LE(value: number, offset?: number): number;
  readInt16BE(offset?: number): number;
  writeInt16BE(value: number, offset?: number): number;
  readUInt16LE(offset?: number): number;
  writeUInt16LE(value: number, offset?: number): number;
  readUInt16BE(offset?: number): number;
  writeUInt16BE(value: number, offset?: number): number;
  readInt32LE(offset?: number): number;
  writeInt32LE(value: number, offset?: number): number;
  readInt32BE(offset?: number): number;
  writeInt32BE(value: number, offset?: number): number;
  readUInt32LE(offset?: number): number;
  writeUInt32LE(value: number, offset?: number): number;
  readUInt32BE(offset?: number): number;
  writeUInt32BE(value: number, offset?: number): number;
  readFloatLE(offset?: number): number;
  writeFloatLE(value: number, offset?: number): number;
  readFloatBE(offset?: number): number;
  writeFloatBE(value: number, offset?: number): number;
  readDoubleLE(offset?: number): number;
  writeDoubleLE(value: number, offset?: number): number;
  readDoubleBE(offset?: number): number;
  writeDoubleBE(value: number, offset?: number): number;
  readBigInt64LE(offset?: number): bigint;
  writeBigInt64LE(value: bigint, offset?: number): number;
  readBigInt64BE(offset?: number): bigint;
  writeBigInt64BE(value: bigint, offset?: number): number;
  readBigUInt64LE(offset?: number): bigint;
  writeBigUInt64LE(value: bigint, offset?: number): number;
  readBigUInt64BE(offset?: number): bigint;
  writeBigUInt64BE(value: bigint, offset?: number): number;
  readIntLE(offset: number, byteLength: number): number;
  writeIntLE(value: number, offset: number, byteLength: number): number;
  readIntBE(offset: number, byteLength: number): number;
  writeIntBE(value: number, offset: number, byteLength: number): number;
  readUIntLE(offset: number, byteLength: number): number;
  writeUIntLE(value: number, offset: number, byteLength: number): number;
  readUIntBE(offset: number, byteLength: number): number;
  writeUIntBE(value: number, offset: number, byteLength: number): number;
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
interface BufferConstructor {
  prototype: Buffer;
  from(value: string, encoding?: BufferEncoding): Buffer;
  from(value: ArrayBuffer | SharedArrayBuffer, byteOffset?: number, length?: number): Buffer;
  from(value: ArrayLike<number> | Iterable<number> | { type: "Buffer"; data: number[] }): Buffer;
  of(...bytes: number[]): Buffer;
  alloc(size: number, fill?: string | Uint8Array | number, encoding?: BufferEncoding): Buffer;
  allocUnsafe(size: number): Buffer;
  allocUnsafeSlow(size: number): Buffer;
  isBuffer(value: any): value is Buffer;
  isEncoding(encoding: string): encoding is BufferEncoding;
  byteLength(value: string | ArrayBuffer | ArrayBufferView, encoding?: BufferEncoding): number;
  concat(list: readonly Uint8Array[], totalLength?: number): Buffer;
  compare(a: Uint8Array, b: Uint8Array): -1 | 0 | 1;
}
/** Node's `Buffer`: bytes with text, base64 and hex conversions. @group PocketOne */
declare var Buffer: BufferConstructor;

/** The global object. @group PocketOne */
declare var global: typeof globalThis;
/** The global object, as in browsers. @group PocketOne */
declare var self: typeof globalThis;
/** Runs `callback` after what's already queued. @group PocketOne */
declare function setImmediate<A extends any[]>(callback: (...args: A) => void, ...args: A): any;
/** Cancels a `setImmediate`. @group PocketOne */
declare function clearImmediate(id: any): void;

/** @group PocketOne */
interface URL {
  hash: string;
  host: string;
  hostname: string;
  href: string;
  readonly origin: string;
  password: string;
  pathname: string;
  port: string;
  protocol: string;
  search: string;
  readonly searchParams: URLSearchParams;
  username: string;
  toString(): string;
  toJSON(): string;
}
/** Parses and edits a URL. @group PocketOne */
declare var URL: {
  prototype: URL;
  new (url: string | URL, base?: string | URL): URL;
  canParse(url: string | URL, base?: string | URL): boolean;
  parse(url: string | URL, base?: string | URL): URL | null;
};

/** @group PocketOne */
interface URLSearchParams {
  readonly size: number;
  append(name: string, value: string): void;
  delete(name: string, value?: string): void;
  get(name: string): string | null;
  getAll(name: string): string[];
  has(name: string, value?: string): boolean;
  set(name: string, value: string): void;
  sort(): void;
  toString(): string;
  forEach(callback: (value: string, key: string, parent: URLSearchParams) => void, thisArg?: any): void;
  entries(): IterableIterator<[string, string]>;
  keys(): IterableIterator<string>;
  values(): IterableIterator<string>;
  [Symbol.iterator](): IterableIterator<[string, string]>;
}
/** Reads and builds a query string. @group PocketOne */
declare var URLSearchParams: {
  prototype: URLSearchParams;
  new (init?: string | URLSearchParams | Record<string, string> | Iterable<[string, string]> | string[][]): URLSearchParams;
};

/** @group PocketOne */
interface TextEncoder {
  readonly encoding: string;
  encode(text?: string): Uint8Array;
  encodeInto(text: string, target: Uint8Array): { read: number; written: number };
}
/** Text to UTF-8 bytes. @group PocketOne */
declare var TextEncoder: { prototype: TextEncoder; new (): TextEncoder };

/** @group PocketOne */
interface TextDecoder {
  readonly encoding: string;
  readonly fatal: boolean;
  readonly ignoreBOM: boolean;
  decode(bytes?: ArrayBuffer | ArrayBufferView, options?: { stream?: boolean }): string;
}
/** Bytes to text, in any encoding browsers know. @group PocketOne */
declare var TextDecoder: {
  prototype: TextDecoder;
  new (encoding?: string, options?: { fatal?: boolean; ignoreBOM?: boolean }): TextDecoder;
};

/** Decodes base64 to a string of bytes. @group PocketOne */
declare function atob(data: string): string;
/** Encodes a string of bytes as base64. @group PocketOne */
declare function btoa(data: string): string;
/** Copies a value deeply: maps, sets, dates, errors, typed arrays and references to itself included. @group PocketOne */
declare function structuredClone<T>(value: T, options?: { transfer?: any[] }): T;

/** @group PocketOne */
interface Crypto {
  /** Fills an integer typed array with random values. */
  getRandomValues<T extends ArrayBufferView | null>(array: T): T;
  /** A random version 4 UUID. */
  randomUUID(): `${string}-${string}-${string}-${string}-${string}`;
  /** Hashes, signatures, encryption and keys. */
  readonly subtle: SubtleCrypto;
}
/** Random values and web cryptography. @group PocketOne */
declare var crypto: Crypto;

/** @group PocketOne */
interface Performance {
  readonly timeOrigin: number;
  /** Milliseconds since the app's JS started, with fractions. */
  now(): number;
}
/** @group PocketOne */
declare var performance: Performance;

/** @group PocketOne */
interface Navigator {
  readonly storage: StorageManager;
  readonly userAgent: string;
}
/** @group PocketOne */
declare var navigator: Navigator;

/** Text kept under keys. An item can be read and written as a property too. @group PocketOne */
interface Storage {
  readonly length: number;
  key(index: number): string | null;
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
  clear(): void;
  [name: string]: any;
}
/** @group PocketOne */
declare var Storage: { prototype: Storage };
/**
 * Text kept in the app's key-value store, up to 1 MiB an item. Everyone who uses the app shares it, so never keep one
 * visitor's data in it. It throws when the app has no key-value store, and at the top level of a hook file, before the
 * database is open. Workers don't have it.
 * @example
 * localStorage.setItem("lastSync", new Date().toISOString())
 * const last = localStorage.getItem("lastSync") // null when there is none
 * @group PocketOne
 */
declare var localStorage: Storage;
/**
 * Text kept in memory until the app stops or its hooks reload. Everyone who uses the app shares it, so never keep one
 * visitor's data in it. Workers don't have it.
 * @example
 * sessionStorage.setItem("started", new Date().toISOString())
 * @group PocketOne
 */
declare var sessionStorage: Storage;

/** @group PocketOne */
interface DOMException extends Error {
  readonly code: number;
}
/** The error web APIs throw. @group PocketOne */
declare var DOMException: { prototype: DOMException; new (message?: string, nameOrOptions?: string | { name?: string; cause?: any }): DOMException };

/** @group PocketOne */
interface Event {
  readonly type: string;
  readonly target: EventTarget | null;
  readonly currentTarget: EventTarget | null;
  readonly bubbles: boolean;
  readonly cancelable: boolean;
  readonly composed: boolean;
  readonly defaultPrevented: boolean;
  readonly timeStamp: number;
  preventDefault(): void;
  stopPropagation(): void;
  stopImmediatePropagation(): void;
}
/** @group PocketOne */
declare var Event: { prototype: Event; new (type: string, init?: { bubbles?: boolean; cancelable?: boolean; composed?: boolean }): Event };

/** @group PocketOne */
interface EventTarget {
  addEventListener(type: string, listener: ((event: any) => void) | { handleEvent(event: any): void } | null, options?: boolean | { once?: boolean; capture?: boolean; passive?: boolean }): void;
  removeEventListener(type: string, listener: ((event: any) => void) | { handleEvent(event: any): void } | null, options?: boolean | { capture?: boolean }): void;
  dispatchEvent(event: Event): boolean;
}
/** @group PocketOne */
declare var EventTarget: { prototype: EventTarget; new (): EventTarget };

/** @group PocketOne */
declare var CustomEvent: { prototype: Event & { readonly detail: any }; new <T = any>(type: string, init?: { detail?: T; bubbles?: boolean; cancelable?: boolean; composed?: boolean }): Event & { readonly detail: T } };

/** @group PocketOne */
interface AbortSignal extends EventTarget {
  readonly aborted: boolean;
  readonly reason: any;
  onabort: ((event: any) => void) | null;
  throwIfAborted(): void;
}
/** Says when to stop: pass one to `fetch`, a stream or `fs/promises`. @group PocketOne */
declare var AbortSignal: {
  prototype: AbortSignal;
  new (): AbortSignal;
  abort(reason?: any): AbortSignal;
  /** Aborts after `ms` milliseconds. */
  timeout(ms: number): AbortSignal;
  /** Aborts when any of `signals` does. */
  any(signals: Iterable<AbortSignal>): AbortSignal;
};
/** @group PocketOne */
interface AbortController {
  readonly signal: AbortSignal;
  abort(reason?: any): void;
}
/** @group PocketOne */
declare var AbortController: { prototype: AbortController; new (): AbortController };

/** @group PocketOne */
type BufferSource = ArrayBufferView | ArrayBuffer;
/** @group PocketOne */
type BlobPart = BufferSource | Blob | string;
/** @group PocketOne */
interface Blob {
  readonly size: number;
  readonly type: string;
  arrayBuffer(): Promise<ArrayBuffer>;
  bytes(): Promise<Uint8Array>;
  slice(start?: number, end?: number, type?: string): Blob;
  stream(): ReadableStream<Uint8Array>;
  text(): Promise<string>;
}
/** Bytes with a type. @group PocketOne */
declare var Blob: { prototype: Blob; new (parts?: Iterable<BlobPart>, options?: { type?: string; endings?: "transparent" | "native" }): Blob };
/** @group PocketOne */
interface File extends Blob {
  readonly name: string;
  readonly lastModified: number;
}
/** A `Blob` with a name. @group PocketOne */
declare var File: { prototype: File; new (parts: Iterable<BlobPart>, name: string, options?: { type?: string; lastModified?: number }): File };

/** @group PocketOne */
interface FormData {
  delete(name: string): void;
  get(name: string): File | string | null;
  getAll(name: string): (File | string)[];
  has(name: string): boolean;
  forEach(callback: (value: File | string, key: string, parent: FormData) => void, thisArg?: any): void;
  entries(): IterableIterator<[string, File | string]>;
  keys(): IterableIterator<string>;
  values(): IterableIterator<File | string>;
  [Symbol.iterator](): IterableIterator<[string, File | string]>;
}
/** A form's fields and files, for `fetch` and `$http.send`. @group PocketOne */
declare var FormData: { prototype: FormData; new (): FormData };

// ---- streams ----

/** @group PocketOne */
interface QueuingStrategy<T = any> { highWaterMark?: number; size?(chunk: T): number }
/** @group PocketOne */
type ReadableStreamReadResult<T> = { done: false; value: T } | { done: true; value: T | undefined };
/** @group PocketOne */
interface ReadableStreamDefaultController<R = any> {
  readonly desiredSize: number | null;
  close(): void;
  enqueue(chunk?: R): void;
  error(reason?: any): void;
}
/** @group PocketOne */
interface ReadableByteStreamController {
  readonly byobRequest: { readonly view: ArrayBufferView | null; respond(bytesWritten: number): void; respondWithNewView(view: ArrayBufferView): void } | null;
  readonly desiredSize: number | null;
  close(): void;
  enqueue(chunk: ArrayBufferView): void;
  error(reason?: any): void;
}
/** @group PocketOne */
interface ReadableStreamDefaultReader<R = any> {
  readonly closed: Promise<undefined>;
  cancel(reason?: any): Promise<void>;
  read(): Promise<ReadableStreamReadResult<R>>;
  releaseLock(): void;
}
/** @group PocketOne */
declare var ReadableStreamDefaultReader: { prototype: ReadableStreamDefaultReader; new <R = any>(stream: ReadableStream<R>): ReadableStreamDefaultReader<R> };
/** @group PocketOne */
interface ReadableStreamBYOBReader {
  readonly closed: Promise<undefined>;
  cancel(reason?: any): Promise<void>;
  read<T extends ArrayBufferView>(view: T, options?: { min?: number }): Promise<ReadableStreamReadResult<T>>;
  releaseLock(): void;
}
/** @group PocketOne */
declare var ReadableStreamBYOBReader: { prototype: ReadableStreamBYOBReader; new (stream: ReadableStream): ReadableStreamBYOBReader };
/** @group PocketOne */
interface StreamPipeOptions { preventClose?: boolean; preventAbort?: boolean; preventCancel?: boolean; signal?: AbortSignal }
/** @group PocketOne */
interface ReadableStream<R = any> {
  readonly locked: boolean;
  cancel(reason?: any): Promise<void>;
  getReader(): ReadableStreamDefaultReader<R>;
  getReader(options: { mode: "byob" }): ReadableStreamBYOBReader;
  pipeThrough<T>(transform: { writable: WritableStream<R>; readable: ReadableStream<T> }, options?: StreamPipeOptions): ReadableStream<T>;
  pipeTo(destination: WritableStream<R>, options?: StreamPipeOptions): Promise<void>;
  tee(): [ReadableStream<R>, ReadableStream<R>];
  values(options?: { preventCancel?: boolean }): AsyncIterableIterator<R>;
  [Symbol.asyncIterator](options?: { preventCancel?: boolean }): AsyncIterableIterator<R>;
}
/** Data that arrives in pieces: `for await (const piece of stream)`. @group PocketOne */
declare var ReadableStream: {
  prototype: ReadableStream;
  new (source: { type: "bytes"; autoAllocateChunkSize?: number; start?(controller: ReadableByteStreamController): any; pull?(controller: ReadableByteStreamController): void | PromiseLike<void>; cancel?(reason?: any): void | PromiseLike<void> }, strategy?: { highWaterMark?: number }): ReadableStream<Uint8Array>;
  new <R = any>(source?: { type?: undefined; start?(controller: ReadableStreamDefaultController<R>): any; pull?(controller: ReadableStreamDefaultController<R>): void | PromiseLike<void>; cancel?(reason?: any): void | PromiseLike<void> }, strategy?: QueuingStrategy<R>): ReadableStream<R>;
  from<R>(items: Iterable<R> | AsyncIterable<R>): ReadableStream<R>;
};
/** @group PocketOne */
interface WritableStreamDefaultWriter<W = any> {
  readonly closed: Promise<undefined>;
  readonly desiredSize: number | null;
  readonly ready: Promise<undefined>;
  abort(reason?: any): Promise<void>;
  close(): Promise<void>;
  releaseLock(): void;
  write(chunk?: W): Promise<void>;
}
/** @group PocketOne */
declare var WritableStreamDefaultWriter: { prototype: WritableStreamDefaultWriter; new <W = any>(stream: WritableStream<W>): WritableStreamDefaultWriter<W> };
/** @group PocketOne */
interface WritableStreamDefaultController { readonly signal: AbortSignal; error(reason?: any): void }
/** @group PocketOne */
interface WritableStream<W = any> {
  readonly locked: boolean;
  abort(reason?: any): Promise<void>;
  close(): Promise<void>;
  getWriter(): WritableStreamDefaultWriter<W>;
}
/** Takes data in pieces. @group PocketOne */
declare var WritableStream: {
  prototype: WritableStream;
  new <W = any>(sink?: { start?(controller: WritableStreamDefaultController): any; write?(chunk: W, controller: WritableStreamDefaultController): void | PromiseLike<void>; close?(): void | PromiseLike<void>; abort?(reason?: any): void | PromiseLike<void> }, strategy?: QueuingStrategy<W>): WritableStream<W>;
};
/** @group PocketOne */
interface TransformStreamDefaultController<O = any> { readonly desiredSize: number | null; enqueue(chunk?: O): void; error(reason?: any): void; terminate(): void }
/** @group PocketOne */
interface TransformStream<I = any, O = any> { readonly readable: ReadableStream<O>; readonly writable: WritableStream<I> }
/** Changes data on its way from one stream to another. @group PocketOne */
declare var TransformStream: {
  prototype: TransformStream;
  new <I = any, O = any>(transformer?: { start?(controller: TransformStreamDefaultController<O>): any; transform?(chunk: I, controller: TransformStreamDefaultController<O>): void | PromiseLike<void>; flush?(controller: TransformStreamDefaultController<O>): void | PromiseLike<void>; cancel?(reason?: any): void | PromiseLike<void> }, writable?: QueuingStrategy<I>, readable?: QueuingStrategy<O>): TransformStream<I, O>;
};
/** @group PocketOne */
declare var ByteLengthQueuingStrategy: { new (init: { highWaterMark: number }): QueuingStrategy<ArrayBufferView> };
/** @group PocketOne */
declare var CountQueuingStrategy: { new (init: { highWaterMark: number }): QueuingStrategy };
/** Text to UTF-8 bytes, as a stream. @group PocketOne */
declare var TextEncoderStream: { new (): TransformStream<string, Uint8Array> & { readonly encoding: string } };
/** Bytes to text, as a stream. @group PocketOne */
declare var TextDecoderStream: { new (encoding?: string, options?: { fatal?: boolean; ignoreBOM?: boolean }): TransformStream<BufferSource, string> & { readonly encoding: string } };
/** @group PocketOne */
type CompressionFormat = "gzip" | "deflate" | "deflate-raw" | "brotli";
/** Compresses a stream. @group PocketOne */
declare var CompressionStream: { new (format: CompressionFormat): TransformStream<BufferSource, Uint8Array> };
/** Decompresses a stream. @group PocketOne */
declare var DecompressionStream: { new (format: CompressionFormat): TransformStream<BufferSource, Uint8Array> };

// ---- fetch ----

/** @group PocketOne */
type HeadersInit = Headers | [string, string][] | Record<string, string>;
/** @group PocketOne */
interface Headers {
  append(name: string, value: string): void;
  delete(name: string): void;
  get(name: string): string | null;
  getSetCookie(): string[];
  has(name: string): boolean;
  set(name: string, value: string): void;
  forEach(callback: (value: string, key: string, parent: Headers) => void, thisArg?: any): void;
  entries(): IterableIterator<[string, string]>;
  keys(): IterableIterator<string>;
  values(): IterableIterator<string>;
  [Symbol.iterator](): IterableIterator<[string, string]>;
}
/** @group PocketOne */
declare var Headers: { prototype: Headers; new (init?: HeadersInit): Headers };
/** @group PocketOne */
type BodyInit = string | BufferSource | Blob | FormData | URLSearchParams | ReadableStream;
/** @group PocketOne */
interface Body {
  readonly body: ReadableStream<Uint8Array> | null;
  readonly bodyUsed: boolean;
  arrayBuffer(): Promise<ArrayBuffer>;
  blob(): Promise<Blob>;
  bytes(): Promise<Uint8Array>;
  formData(): Promise<FormData>;
  json(): Promise<any>;
  text(): Promise<string>;
}
/** @group PocketOne */
interface RequestInit {
  method?: string;
  headers?: HeadersInit;
  body?: BodyInit | null;
  redirect?: "follow" | "error" | "manual";
  signal?: AbortSignal | null;
  /** Needed when `body` is a stream. */
  duplex?: "half";
}
/** @group PocketOne */
interface Request extends Body {
  readonly headers: Headers;
  readonly method: string;
  readonly redirect: string;
  readonly signal: AbortSignal;
  readonly url: string;
  clone(): Request;
}
/** @group PocketOne */
declare var Request: { prototype: Request; new (input: string | URL | Request, init?: RequestInit): Request };
/** @group PocketOne */
interface ResponseInit { status?: number; statusText?: string; headers?: HeadersInit }
/** @group PocketOne */
interface Response extends Body {
  readonly headers: Headers;
  readonly ok: boolean;
  readonly redirected: boolean;
  readonly status: number;
  readonly statusText: string;
  readonly type: string;
  readonly url: string;
  clone(): Response;
}
/** @group PocketOne */
declare var Response: {
  prototype: Response;
  new (body?: BodyInit | null, init?: ResponseInit): Response;
  error(): Response;
  json(data: any, init?: ResponseInit): Response;
  redirect(url: string | URL, status?: number): Response;
};
/**
 * Sends an HTTP request, as in browsers and Node. The promise resolves when the headers arrive.
 *
 * ```js
 * const res = await fetch("https://api.example.com/items", { signal: AbortSignal.timeout(5000) })
 * if (!res.ok) throw new Error("the API answered " + res.status)
 * const items = await res.json()
 * ```
 *
 * @group PocketOne
 */
declare function fetch(input: string | URL | Request, init?: RequestInit): Promise<Response>;

/** @group PocketOne */
interface MessageEvent<T = any> extends Event { readonly data: T; readonly origin: string; readonly lastEventId: string; readonly source: any; readonly ports: readonly MessagePort[] }
/** @group PocketOne */
declare var MessageEvent: { prototype: MessageEvent; new <T>(type: string, init?: { data?: T; origin?: string; lastEventId?: string; source?: any; ports?: MessagePort[] }): MessageEvent<T> };
/** @group PocketOne */
interface CloseEvent extends Event { readonly code: number; readonly reason: string; readonly wasClean: boolean }
/** @group PocketOne */
declare var CloseEvent: { prototype: CloseEvent; new (type: string, init?: { code?: number; reason?: string; wasClean?: boolean }): CloseEvent };
/** @group PocketOne */
interface ErrorEvent extends Event { readonly message: string; readonly filename: string; readonly lineno: number; readonly colno: number; readonly error: any }
/** @group PocketOne */
declare var ErrorEvent: { prototype: ErrorEvent; new (type: string, init?: { message?: string; filename?: string; lineno?: number; colno?: number; error?: any }): ErrorEvent };

/** @group PocketOne */
interface WebSocket extends EventTarget {
  binaryType: "blob" | "arraybuffer";
  readonly bufferedAmount: number;
  readonly extensions: string;
  readonly protocol: string;
  readonly readyState: number;
  readonly url: string;
  onopen: ((event: Event) => void) | null;
  onmessage: ((event: MessageEvent) => void) | null;
  onerror: ((event: Event) => void) | null;
  onclose: ((event: CloseEvent) => void) | null;
  close(code?: number, reason?: string): void;
  send(data: string | BufferSource | Blob): void;
  readonly CONNECTING: 0;
  readonly OPEN: 1;
  readonly CLOSING: 2;
  readonly CLOSED: 3;
}
/** A WebSocket client. As in Node, `{ protocols, headers }` in place of the protocols also sets request headers. @group PocketOne */
declare var WebSocket: {
  prototype: WebSocket;
  new (url: string | URL, protocols?: string | string[] | { protocols?: string | string[]; headers?: HeadersInit }): WebSocket;
  readonly CONNECTING: 0;
  readonly OPEN: 1;
  readonly CLOSING: 2;
  readonly CLOSED: 3;
};

// ---- crypto.subtle ----

/** @group PocketOne */
interface CryptoKey {
  readonly algorithm: { name: string; [option: string]: any };
  readonly extractable: boolean;
  readonly type: "public" | "private" | "secret";
  readonly usages: string[];
}
/** @group PocketOne */
declare var CryptoKey: { prototype: CryptoKey };
/** @group PocketOne */
type CryptoAlgorithm = string | { name: string; [option: string]: any };
/** @group PocketOne */
interface SubtleCrypto {
  decrypt(algorithm: CryptoAlgorithm, key: CryptoKey, data: BufferSource): Promise<ArrayBuffer>;
  deriveBits(algorithm: CryptoAlgorithm, key: CryptoKey, length?: number | null): Promise<ArrayBuffer>;
  deriveKey(algorithm: CryptoAlgorithm, key: CryptoKey, derived: CryptoAlgorithm, extractable: boolean, usages: string[]): Promise<CryptoKey>;
  digest(algorithm: CryptoAlgorithm, data: BufferSource): Promise<ArrayBuffer>;
  encrypt(algorithm: CryptoAlgorithm, key: CryptoKey, data: BufferSource): Promise<ArrayBuffer>;
  exportKey(format: "jwk", key: CryptoKey): Promise<{ [member: string]: any }>;
  exportKey(format: "raw" | "pkcs8" | "spki", key: CryptoKey): Promise<ArrayBuffer>;
  generateKey(algorithm: CryptoAlgorithm, extractable: boolean, usages: string[]): Promise<any>;
  importKey(format: "jwk", key: { [member: string]: any }, algorithm: CryptoAlgorithm, extractable: boolean, usages: string[]): Promise<CryptoKey>;
  importKey(format: "raw" | "pkcs8" | "spki", key: BufferSource, algorithm: CryptoAlgorithm, extractable: boolean, usages: string[]): Promise<CryptoKey>;
  sign(algorithm: CryptoAlgorithm, key: CryptoKey, data: BufferSource): Promise<ArrayBuffer>;
  unwrapKey(format: "raw" | "pkcs8" | "spki" | "jwk", wrapped: BufferSource, key: CryptoKey, algorithm: CryptoAlgorithm, keyAlgorithm: CryptoAlgorithm, extractable: boolean, usages: string[]): Promise<CryptoKey>;
  verify(algorithm: CryptoAlgorithm, key: CryptoKey, signature: BufferSource, data: BufferSource): Promise<boolean>;
  wrapKey(format: "raw" | "pkcs8" | "spki" | "jwk", key: CryptoKey, wrapping: CryptoKey, algorithm: CryptoAlgorithm): Promise<ArrayBuffer>;
}
/** @group PocketOne */
declare var SubtleCrypto: { prototype: SubtleCrypto };

// ---- workers ----

/** @group PocketOne */
interface MessagePort extends EventTarget {
  onmessage: ((event: MessageEvent) => void) | null;
  onmessageerror: ((event: MessageEvent) => void) | null;
  close(): void;
  postMessage(message: any, transfer?: any[] | { transfer?: any[] }): void;
  start(): void;
}
/** @group PocketOne */
declare var MessagePort: { prototype: MessagePort };
/** @group PocketOne */
interface MessageChannel { readonly port1: MessagePort; readonly port2: MessagePort }
/** Two connected ports. @group PocketOne */
declare var MessageChannel: { prototype: MessageChannel; new (): MessageChannel };
/** @group PocketOne */
interface Worker extends EventTarget {
  onmessage: ((event: MessageEvent) => void) | null;
  onmessageerror: ((event: MessageEvent) => void) | null;
  onerror: ((event: ErrorEvent) => void) | null;
  postMessage(message: any, transfer?: any[] | { transfer?: any[] }): void;
  /** Stops the worker at once, whatever it is doing. */
  terminate(): void;
}
/**
 * Runs a script of the app on its own thread, for work that would keep the app from serving requests. It gets copies of
 * what `postMessage` sends; it has the web and Node APIs, but no `$app` or hooks.
 *
 * ```js
 * const worker = new Worker(new URL("./lib/report.mjs", import.meta.url)) // or a path from pb_hooks
 * worker.onmessage = (e) => { console.log(e.data); worker.terminate() }
 * worker.postMessage({ rows })
 * ```
 *
 * @group PocketOne
 */
declare var Worker: { prototype: Worker; new (script: string | URL, options?: { name?: string; type?: "module" | "classic" }): Worker };
/** In a worker: called with each message from `worker.postMessage`. @group PocketOne */
declare var onmessage: ((event: MessageEvent) => void) | null;
/** In a worker: sends a message to the `Worker`'s `onmessage`. @group PocketOne */
declare function postMessage(message: any, transfer?: any[] | { transfer?: any[] }): void;
/** In a worker: ends it. @group PocketOne */
declare function close(): void;

// ---- the web file system ----

/** @group PocketOne */
interface StorageManager {
  /**
   * The root folder of the app's web file system, kept in `pb_data/opfs`.
   *
   * ```js
   * const root = await navigator.storage.getDirectory()
   * const file = await root.getFileHandle("notes.txt", { create: true })
   * const out = await file.createWritable()
   * await out.write("hello")
   * await out.close()
   * ```
   */
  getDirectory(): Promise<FileSystemDirectoryHandle>;
  persist(): Promise<boolean>;
  persisted(): Promise<boolean>;
}
/** @group PocketOne */
interface FileSystemHandle {
  readonly kind: "file" | "directory";
  readonly name: string;
  isSameEntry(other: FileSystemHandle): Promise<boolean>;
}
/** @group PocketOne */
declare var FileSystemHandle: { prototype: FileSystemHandle };
/** @group PocketOne */
interface FileSystemFileHandle extends FileSystemHandle {
  readonly kind: "file";
  /** In a worker: reads and writes the file in place. */
  createSyncAccessHandle(options?: { mode?: "readwrite" | "read-only" | "readwrite-unsafe" }): Promise<FileSystemSyncAccessHandle>;
  /** Writes a copy that replaces the file when it is closed. */
  createWritable(options?: { keepExistingData?: boolean }): Promise<FileSystemWritableFileStream>;
  getFile(): Promise<File>;
}
/** @group PocketOne */
declare var FileSystemFileHandle: { prototype: FileSystemFileHandle };
/** @group PocketOne */
interface FileSystemDirectoryHandle extends FileSystemHandle {
  readonly kind: "directory";
  getDirectoryHandle(name: string, options?: { create?: boolean }): Promise<FileSystemDirectoryHandle>;
  getFileHandle(name: string, options?: { create?: boolean }): Promise<FileSystemFileHandle>;
  removeEntry(name: string, options?: { recursive?: boolean }): Promise<void>;
  resolve(descendant: FileSystemHandle): Promise<string[] | null>;
  entries(): AsyncIterableIterator<[string, FileSystemDirectoryHandle | FileSystemFileHandle]>;
  keys(): AsyncIterableIterator<string>;
  values(): AsyncIterableIterator<FileSystemDirectoryHandle | FileSystemFileHandle>;
  [Symbol.asyncIterator](): AsyncIterableIterator<[string, FileSystemDirectoryHandle | FileSystemFileHandle]>;
}
/** @group PocketOne */
declare var FileSystemDirectoryHandle: { prototype: FileSystemDirectoryHandle };
/** @group PocketOne */
interface FileSystemWritableFileStream extends WritableStream {
  seek(position: number): Promise<void>;
  truncate(size: number): Promise<void>;
  write(data: BlobPart | { type: "write"; data: BlobPart; position?: number } | { type: "seek"; position: number } | { type: "truncate"; size: number }): Promise<void>;
}
/** @group PocketOne */
declare var FileSystemWritableFileStream: { prototype: FileSystemWritableFileStream };
/** @group PocketOne */
interface FileSystemSyncAccessHandle {
  close(): void;
  flush(): void;
  getSize(): number;
  read(buffer: BufferSource, options?: { at?: number }): number;
  truncate(size: number): void;
  write(buffer: BufferSource, options?: { at?: number }): number;
}
/** @group PocketOne */
declare var FileSystemSyncAccessHandle: { prototype: FileSystemSyncAccessHandle };

/** Runs WebAssembly modules, as in browsers. For a WASI program, see `node:wasi`. @group PocketOne */
declare namespace WebAssembly {
  interface CompileError extends Error {}
  var CompileError: { prototype: CompileError; new (message?: string): CompileError };
  interface LinkError extends Error {}
  var LinkError: { prototype: LinkError; new (message?: string): LinkError };
  interface RuntimeError extends Error {}
  var RuntimeError: { prototype: RuntimeError; new (message?: string): RuntimeError };
  type ExternKind = "function" | "global" | "memory" | "table";
  type ValueType = "i32" | "i64" | "f32" | "f64" | "anyfunc" | "externref";
  type Exports = Record<string, any>;
  type Imports = Record<string, Record<string, any>>;
  interface Module {}
  var Module: {
    prototype: Module;
    new (bytes: BufferSource): Module;
    customSections(module: Module, name: string): ArrayBuffer[];
    exports(module: Module): { name: string; kind: ExternKind }[];
    imports(module: Module): { module: string; name: string; kind: ExternKind }[];
  };
  interface Instance { readonly exports: Exports }
  var Instance: { prototype: Instance; new (module: Module, imports?: Imports): Instance };
  interface Memory { readonly buffer: ArrayBuffer; grow(pages: number): number }
  var Memory: { prototype: Memory; new (descriptor: { initial: number; maximum?: number }): Memory };
  interface Table { readonly length: number; get(index: number): any; grow(delta: number, value?: any): number; set(index: number, value?: any): void }
  var Table: { prototype: Table; new (descriptor: { element: "anyfunc" | "externref"; initial: number; maximum?: number }, value?: any): Table };
  interface Global { value: any; valueOf(): any }
  var Global: { prototype: Global; new (descriptor: { value: ValueType; mutable?: boolean }, value?: any): Global };
  function validate(bytes: BufferSource): boolean;
  function compile(bytes: BufferSource): Promise<Module>;
  function compileStreaming(response: Response | PromiseLike<Response>): Promise<Module>;
  function instantiate(bytes: BufferSource, imports?: Imports): Promise<{ module: Module; instance: Instance }>;
  function instantiate(module: Module, imports?: Imports): Promise<Instance>;
  function instantiateStreaming(response: Response | PromiseLike<Response>, imports?: Imports): Promise<{ module: Module; instance: Instance }>;
}

// Node's built-in modules, by either name: "fs" or "node:fs". With @types/node installed, its declarations add to these.
declare module "path" {
  export interface ParsedPath { root: string; dir: string; base: string; ext: string; name: string }
  export function resolve(...paths: string[]): string;
  export function normalize(path: string): string;
  export function isAbsolute(path: string): boolean;
  export function join(...paths: string[]): string;
  export function relative(from: string, to: string): string;
  export function dirname(path: string): string;
  export function basename(path: string, suffix?: string): string;
  export function extname(path: string): string;
  export function format(path: Partial<ParsedPath>): string;
  export function parse(path: string): ParsedPath;
  export function matchesGlob(path: string, pattern: string): boolean;
  export const sep: string;
  export const delimiter: string;
  export const posix: any;
  export const win32: any;
}
declare module "node:path" {
  export * from "path";
}
declare module "fs" {
  import { Readable, Writable } from "stream";
  export type PathLike = string | Uint8Array | URL;
  export type WriteOptions = BufferEncoding | { encoding?: BufferEncoding | null; mode?: number | string; flag?: string } | null;
  export interface Stats {
    isFile(): boolean;
    isDirectory(): boolean;
    isSymbolicLink(): boolean;
    isFIFO(): boolean;
    isSocket(): boolean;
    isBlockDevice(): boolean;
    isCharacterDevice(): boolean;
    size: number;
    mode: number;
    ino: number;
    dev: number;
    nlink: number;
    uid: number;
    gid: number;
    atimeMs: number;
    mtimeMs: number;
    ctimeMs: number;
    birthtimeMs: number;
    atime: Date;
    mtime: Date;
    ctime: Date;
    birthtime: Date;
  }
  export type CopyOptions = { recursive?: boolean; force?: boolean; errorOnExist?: boolean; dereference?: boolean; preserveTimestamps?: boolean; verbatimSymlinks?: boolean; mode?: number; filter?: (from: string, to: string) => boolean };
  export type CopyOptionsAsync = { recursive?: boolean; force?: boolean; errorOnExist?: boolean; dereference?: boolean; preserveTimestamps?: boolean; verbatimSymlinks?: boolean; mode?: number; filter?: (from: string, to: string) => boolean | Promise<boolean> };
  export interface Dirent {
    name: string;
    parentPath: string;
    isFile(): boolean;
    isDirectory(): boolean;
    isSymbolicLink(): boolean;
    isFIFO(): boolean;
    isSocket(): boolean;
    isBlockDevice(): boolean;
    isCharacterDevice(): boolean;
  }
  export const constants: { [name: string]: number };
  export const promises: typeof import("fs/promises");
  export type OpenFlags = string | number;
  export type StreamOptions = { encoding?: BufferEncoding; fd?: number | import("fs/promises").FileHandle; flags?: string; mode?: number; autoClose?: boolean; emitClose?: boolean; start?: number; highWaterMark?: number; signal?: AbortSignal };
  export class ReadStream extends Readable { readonly path: string | Buffer; readonly bytesRead: number; readonly pending: boolean; close(callback?: (error?: Error | null) => void): void }
  export class WriteStream extends Writable { readonly path: string | Buffer; readonly bytesWritten: number; readonly pending: boolean; close(callback?: (error?: Error | null) => void): void }
  export interface Dir {
    readonly path: string;
    close(): Promise<void>;
    closeSync(): void;
    read(): Promise<Dirent | null>;
    readSync(): Dirent | null;
    [Symbol.asyncIterator](): AsyncIterableIterator<Dirent>;
  }
  export function createReadStream(path: PathLike, options?: BufferEncoding | (StreamOptions & { end?: number })): ReadStream;
  export function createWriteStream(path: PathLike, options?: BufferEncoding | (StreamOptions & { flush?: boolean })): WriteStream;
  /** A `Blob` that reads the file as it is used. */
  export function openAsBlob(path: PathLike, options?: { type?: string }): Promise<Blob>;
  export function opendirSync(path: PathLike, options?: { recursive?: boolean }): Dir;
  export function opendir(path: PathLike, callback: (error: any, dir: Dir) => void): void;
  export function openSync(path: PathLike, flags?: OpenFlags, mode?: number | string): number;
  export function open(path: PathLike, callback: (error: any, fd: number) => void): void;
  export function open(path: PathLike, flags: OpenFlags, callback: (error: any, fd: number) => void): void;
  export function open(path: PathLike, flags: OpenFlags, mode: number | string, callback: (error: any, fd: number) => void): void;
  export function closeSync(fd: number): void;
  export function close(fd: number, callback?: (error: any) => void): void;
  export function readSync(fd: number, buffer: ArrayBufferView, offset?: number, length?: number, position?: number | bigint | null): number;
  export function readSync(fd: number, buffer: ArrayBufferView, options?: { offset?: number; length?: number; position?: number | bigint | null }): number;
  export function read(fd: number, buffer: ArrayBufferView, offset: number, length: number, position: number | bigint | null, callback: (error: any, bytesRead: number, buffer: any) => void): void;
  export function writeSync(fd: number, buffer: ArrayBufferView, offset?: number | null, length?: number | null, position?: number | null): number;
  export function writeSync(fd: number, text: string, position?: number | null, encoding?: BufferEncoding): number;
  export function write(fd: number, buffer: ArrayBufferView, offset: number, length: number, position: number | null, callback: (error: any, bytesWritten: number, buffer: any) => void): void;
  export function write(fd: number, data: ArrayBufferView | string, callback: (error: any, bytesWritten: number, buffer: any) => void): void;
  export function readvSync(fd: number, buffers: ArrayBufferView[], position?: number | null): number;
  export function writevSync(fd: number, buffers: ArrayBufferView[], position?: number | null): number;
  export function fstatSync(fd: number): Stats;
  export function fstat(fd: number, callback: (error: any, result: Stats) => void): void;
  export function fsyncSync(fd: number): void;
  export function fsync(fd: number, callback: (error: any) => void): void;
  export function ftruncateSync(fd: number, length?: number): void;
  export function ftruncate(fd: number, length: number, callback: (error: any) => void): void;
  export function accessSync(path: PathLike, mode?: number): void;
  export function appendFileSync(path: PathLike, data: string | Uint8Array, options?: WriteOptions): void;
  export function chmodSync(path: PathLike, mode: number | string): void;
  export function copyFileSync(from: PathLike, to: PathLike, mode?: number): void;
  export function linkSync(from: PathLike, to: PathLike): void;
  export function lstatSync(path: PathLike): Stats;
  export function mkdirSync(path: PathLike, options?: number | string | { recursive?: boolean; mode?: number | string }): string | undefined;
  export function mkdtempSync(prefix: string): string;
  export function readFileSync(path: PathLike, options?: { encoding?: null; flag?: string } | null): Buffer;
  export function readFileSync(path: PathLike, options: BufferEncoding | { encoding: BufferEncoding; flag?: string }): string;
  export function readdirSync(path: PathLike, options?: BufferEncoding | { encoding?: BufferEncoding; withFileTypes?: false; recursive?: boolean } | null): string[];
  export function readdirSync(path: PathLike, options: { withFileTypes: true; recursive?: boolean }): Dirent[];
  export function readlinkSync(path: PathLike): string;
  export function realpathSync(path: PathLike): string;
  export function renameSync(from: PathLike, to: PathLike): void;
  export function rmSync(path: PathLike, options?: { force?: boolean; recursive?: boolean }): void;
  export function rmdirSync(path: PathLike): void;
  export function statSync(path: PathLike): Stats;
  export function symlinkSync(target: PathLike, path: PathLike, type?: string): void;
  export function truncateSync(path: PathLike, length?: number): void;
  export function unlinkSync(path: PathLike): void;
  export function utimesSync(path: PathLike, atime: number | string | Date, mtime: number | string | Date): void;
  export function writeFileSync(path: PathLike, data: string | ArrayBufferView, options?: WriteOptions): void;
  export function cpSync(from: PathLike, to: PathLike, options?: CopyOptions): void;
  export function cp(from: PathLike, to: PathLike, callback: (error: any) => void): void;
  export function cp(from: PathLike, to: PathLike, options: CopyOptionsAsync, callback: (error: any) => void): void;
  export function existsSync(path: PathLike): boolean;
  export function access(path: PathLike, callback: (error: any) => void): void;
  export function access(path: PathLike, mode: number, callback: (error: any) => void): void;
  export function appendFile(path: PathLike, data: string | Uint8Array, callback: (error: any) => void): void;
  export function appendFile(path: PathLike, data: string | Uint8Array, options: WriteOptions, callback: (error: any) => void): void;
  export function chmod(path: PathLike, mode: number | string, callback: (error: any) => void): void;
  export function copyFile(from: PathLike, to: PathLike, callback: (error: any) => void): void;
  export function copyFile(from: PathLike, to: PathLike, mode: number, callback: (error: any) => void): void;
  export function link(from: PathLike, to: PathLike, callback: (error: any) => void): void;
  export function lstat(path: PathLike, callback: (error: any, result: Stats) => void): void;
  export function mkdir(path: PathLike, callback: (error: any, result: string | undefined) => void): void;
  export function mkdir(path: PathLike, options: number | string | { recursive?: boolean; mode?: number | string }, callback: (error: any, result: string | undefined) => void): void;
  export function mkdtemp(prefix: string, callback: (error: any, result: string) => void): void;
  export function readFile(path: PathLike, callback: (error: any, result: Buffer) => void): void;
  export function readFile(path: PathLike, options: { encoding?: null; flag?: string } | null, callback: (error: any, result: Buffer) => void): void;
  export function readFile(path: PathLike, options: BufferEncoding | { encoding: BufferEncoding; flag?: string }, callback: (error: any, result: string) => void): void;
  export function readdir(path: PathLike, callback: (error: any, result: string[]) => void): void;
  export function readdir(path: PathLike, options: BufferEncoding | { encoding?: BufferEncoding; withFileTypes?: false; recursive?: boolean } | null, callback: (error: any, result: string[]) => void): void;
  export function readdir(path: PathLike, options: { withFileTypes: true; recursive?: boolean }, callback: (error: any, result: Dirent[]) => void): void;
  export function readlink(path: PathLike, callback: (error: any, result: string) => void): void;
  export function realpath(path: PathLike, callback: (error: any, result: string) => void): void;
  export function rename(from: PathLike, to: PathLike, callback: (error: any) => void): void;
  export function rm(path: PathLike, callback: (error: any) => void): void;
  export function rm(path: PathLike, options: { force?: boolean; recursive?: boolean }, callback: (error: any) => void): void;
  export function rmdir(path: PathLike, callback: (error: any) => void): void;
  export function stat(path: PathLike, callback: (error: any, result: Stats) => void): void;
  export function symlink(target: PathLike, path: PathLike, callback: (error: any) => void): void;
  export function symlink(target: PathLike, path: PathLike, type: string, callback: (error: any) => void): void;
  export function truncate(path: PathLike, callback: (error: any) => void): void;
  export function truncate(path: PathLike, length: number, callback: (error: any) => void): void;
  export function unlink(path: PathLike, callback: (error: any) => void): void;
  export function utimes(path: PathLike, atime: number | string | Date, mtime: number | string | Date, callback: (error: any) => void): void;
  export function writeFile(path: PathLike, data: string | ArrayBufferView, callback: (error: any) => void): void;
  export function writeFile(path: PathLike, data: string | ArrayBufferView, options: WriteOptions, callback: (error: any) => void): void;
}
declare module "node:fs" {
  export * from "fs";
}
declare module "fs/promises" {
  import { PathLike, WriteOptions, Stats, Dirent, Dir, CopyOptionsAsync, OpenFlags, StreamOptions, ReadStream, WriteStream } from "fs";
  import EventEmitter = require("events");
  export interface FileHandle extends EventEmitter {
    readonly fd: number;
    appendFile(data: string | Uint8Array, options?: WriteOptions): Promise<void>;
    chmod(mode: number | string): Promise<void>;
    close(): Promise<void>;
    createReadStream(options?: StreamOptions & { end?: number }): ReadStream;
    createWriteStream(options?: StreamOptions): WriteStream;
    datasync(): Promise<void>;
    read<T extends ArrayBufferView>(buffer: T, offset?: number | null, length?: number | null, position?: number | bigint | null): Promise<{ bytesRead: number; buffer: T }>;
    read<T extends ArrayBufferView = Buffer>(options?: { buffer?: T; offset?: number; length?: number; position?: number | bigint | null }): Promise<{ bytesRead: number; buffer: T }>;
    readableWebStream(): ReadableStream<Uint8Array>;
    readFile(options?: { encoding?: null } | null): Promise<Buffer>;
    readFile(options: BufferEncoding | { encoding: BufferEncoding }): Promise<string>;
    stat(): Promise<Stats>;
    sync(): Promise<void>;
    truncate(length?: number): Promise<void>;
    write<T extends ArrayBufferView>(buffer: T, offset?: number | null, length?: number | null, position?: number | null): Promise<{ bytesWritten: number; buffer: T }>;
    write(text: string, position?: number | null, encoding?: BufferEncoding): Promise<{ bytesWritten: number; buffer: string }>;
    writeFile(data: WriteData, options?: WriteOptions): Promise<void>;
  }
  type WriteData = string | ArrayBufferView | Iterable<string | ArrayBufferView> | AsyncIterable<string | ArrayBufferView>;
  export function open(path: PathLike, flags?: OpenFlags, mode?: number | string): Promise<FileHandle>;
  export function opendir(path: PathLike, options?: { recursive?: boolean }): Promise<Dir>;
  export function cp(from: PathLike, to: PathLike, options?: CopyOptionsAsync): Promise<void>;
  export const constants: { [name: string]: number };
  export function access(path: PathLike, mode?: number): Promise<void>;
  export function appendFile(path: PathLike, data: string | Uint8Array, options?: WriteOptions): Promise<void>;
  export function chmod(path: PathLike, mode: number | string): Promise<void>;
  export function copyFile(from: PathLike, to: PathLike, mode?: number): Promise<void>;
  export function link(from: PathLike, to: PathLike): Promise<void>;
  export function lstat(path: PathLike): Promise<Stats>;
  export function mkdir(path: PathLike, options?: number | string | { recursive?: boolean; mode?: number | string }): Promise<string | undefined>;
  export function mkdtemp(prefix: string): Promise<string>;
  export function readFile(path: PathLike, options?: { encoding?: null; flag?: string } | null): Promise<Buffer>;
  export function readFile(path: PathLike, options: BufferEncoding | { encoding: BufferEncoding; flag?: string }): Promise<string>;
  export function readdir(path: PathLike, options?: BufferEncoding | { encoding?: BufferEncoding; withFileTypes?: false; recursive?: boolean } | null): Promise<string[]>;
  export function readdir(path: PathLike, options: { withFileTypes: true; recursive?: boolean }): Promise<Dirent[]>;
  export function readlink(path: PathLike): Promise<string>;
  export function realpath(path: PathLike): Promise<string>;
  export function rename(from: PathLike, to: PathLike): Promise<void>;
  export function rm(path: PathLike, options?: { force?: boolean; recursive?: boolean }): Promise<void>;
  export function rmdir(path: PathLike): Promise<void>;
  export function stat(path: PathLike): Promise<Stats>;
  export function symlink(target: PathLike, path: PathLike, type?: string): Promise<void>;
  export function truncate(path: PathLike, length?: number): Promise<void>;
  export function unlink(path: PathLike): Promise<void>;
  export function utimes(path: PathLike, atime: number | string | Date, mtime: number | string | Date): Promise<void>;
  export function writeFile(path: PathLike | FileHandle, data: WriteData, options?: WriteOptions): Promise<void>;
}
declare module "node:fs/promises" {
  export * from "fs/promises";
}
declare module "os" {
  export const EOL: string;
  export const devNull: string;
  export const constants: any;
  export function platform(): string;
  export function arch(): string;
  export function machine(): string;
  export function type(): string;
  export function release(): string;
  export function version(): string;
  export function endianness(): "BE" | "LE";
  export function hostname(): string;
  export function homedir(): string;
  /** A folder for temporary files the app can write to. */
  export function tmpdir(): string;
  export function userInfo(): { username: string; uid: number; gid: number; shell: string | null; homedir: string };
  export function cpus(): { model: string; speed: number; times: any }[];
  export function availableParallelism(): number;
  export function totalmem(): number;
  export function freemem(): number;
  export function uptime(): number;
  export function loadavg(): number[];
  export function networkInterfaces(): { [name: string]: any[] | undefined };
}
declare module "node:os" {
  export * from "os";
}
declare module "crypto" {
  import { Transform, Writable } from "stream";
  export type BinaryLike = string | ArrayBufferView;
  export type Digest = "hex" | "base64" | "base64url" | "latin1" | "binary";
  export interface Hash extends Transform {
    update(data: string, encoding: BufferEncoding): this;
    update(data: BinaryLike): this;
    digest(): Buffer;
    digest(encoding: Digest): string;
    copy(): Hash;
  }
  export interface Hmac extends Transform {
    update(data: string, encoding: BufferEncoding): this;
    update(data: BinaryLike): this;
    digest(): Buffer;
    digest(encoding: Digest): string;
  }
  export function createHash(algorithm: string): Hash;
  export function createHmac(algorithm: string, key: BinaryLike | ArrayBuffer | KeyObject): Hmac;
  export function hash(algorithm: string, data: BinaryLike, encoding?: Digest): string;
  export function hash(algorithm: string, data: BinaryLike, encoding: "buffer"): Buffer;
  export function getHashes(): string[];
  export function randomBytes(size: number): Buffer;
  export function randomBytes(size: number, callback: (error: any, bytes: Buffer) => void): void;
  export function randomFillSync<T extends ArrayBufferView>(buffer: T, offset?: number, size?: number): T;
  export function randomInt(max: number): number;
  export function randomInt(min: number, max: number): number;
  export function randomUUID(): string;
  export function getRandomValues<T extends ArrayBufferView | null>(array: T): T;
  export function timingSafeEqual(a: ArrayBufferView | ArrayBuffer, b: ArrayBufferView | ArrayBuffer): boolean;
  export function pbkdf2Sync(password: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, iterations: number, keylen: number, digest: string): Buffer;
  export function pbkdf2(password: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, iterations: number, keylen: number, digest: string, callback: (error: any, key: Buffer) => void): void;
  export interface ScryptOptions { cost?: number; N?: number; blockSize?: number; r?: number; parallelization?: number; p?: number; maxmem?: number }
  export function scryptSync(password: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, keylen: number, options?: ScryptOptions): Buffer;
  export function scrypt(password: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, keylen: number, callback: (error: any, key: Buffer) => void): void;
  export function scrypt(password: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, keylen: number, options: ScryptOptions, callback: (error: any, key: Buffer) => void): void;
  export function hkdfSync(digest: string, key: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, info: BinaryLike | ArrayBuffer, length: number): ArrayBuffer;
  export function hkdf(digest: string, key: BinaryLike | ArrayBuffer, salt: BinaryLike | ArrayBuffer, info: BinaryLike | ArrayBuffer, length: number, callback: (error: any, key: ArrayBuffer) => void): void;
  export const webcrypto: Crypto;
  export const subtle: SubtleCrypto;
  export const constants: { [name: string]: any };
  export interface KeyObject {
    readonly type: "secret" | "public" | "private";
    readonly asymmetricKeyType?: "rsa" | "rsa-pss" | "ec" | "ed25519" | "x25519";
    readonly asymmetricKeyDetails?: { [detail: string]: any };
    readonly symmetricKeySize?: number;
    equals(other: KeyObject): boolean;
    export(options: { format: "jwk" }): { [member: string]: any };
    export(options: { type?: string; format: "pem"; cipher?: string; passphrase?: string | Buffer }): string | Buffer;
    export(options?: { type?: string; format?: "der" | "buffer"; cipher?: string; passphrase?: string | Buffer }): Buffer;
  }
  type JwkInput = { key: { [member: string]: any }; format: "jwk" };
  type PemInput = { key: string | Buffer | ArrayBuffer | ArrayBufferView; format?: "pem" | "der"; type?: string; passphrase?: string | Buffer; encoding?: BufferEncoding };
  /** A PEM text, a key object, or either with options. */
  export type KeyLike = string | Buffer | ArrayBufferView | KeyObject | CryptoKey;
  type KeyInput = KeyLike | JwkInput | PemInput | ({ key: KeyLike; padding?: number; saltLength?: number; dsaEncoding?: "der" | "ieee-p1363"; oaepHash?: string; oaepLabel?: ArrayBufferView });
  export function createSecretKey(key: string, encoding: BufferEncoding): KeyObject;
  export function createSecretKey(key: ArrayBuffer | ArrayBufferView): KeyObject;
  export function createPrivateKey(key: string | Buffer | JwkInput | PemInput): KeyObject;
  export function createPublicKey(key: string | Buffer | KeyObject | JwkInput | PemInput): KeyObject;
  export interface KeyPairOptions { modulusLength?: number; publicExponent?: number; namedCurve?: string; hashAlgorithm?: string; publicKeyEncoding?: { type?: string; format: string }; privateKeyEncoding?: { type?: string; format: string; cipher?: string; passphrase?: string } }
  type PairType = "rsa" | "rsa-pss" | "ec" | "ed25519" | "x25519";
  export function generateKeyPairSync(type: PairType, options: KeyPairOptions & { publicKeyEncoding: object; privateKeyEncoding: object }): { publicKey: any; privateKey: any };
  export function generateKeyPairSync(type: PairType, options?: KeyPairOptions): { publicKey: KeyObject; privateKey: KeyObject };
  export function generateKeyPair(type: PairType, options: KeyPairOptions | undefined, callback: (error: any, publicKey: any, privateKey: any) => void): void;
  export function generateKeySync(type: "hmac" | "aes", options: { length: number }): KeyObject;
  export function generateKey(type: "hmac" | "aes", options: { length: number }, callback: (error: any, key: KeyObject) => void): void;
  export interface Cipheriv extends Transform {
    update(data: string, inputEncoding: BufferEncoding | undefined, outputEncoding: BufferEncoding): string;
    update(data: ArrayBufferView, inputEncoding: undefined, outputEncoding: BufferEncoding): string;
    update(data: string, inputEncoding?: BufferEncoding): Buffer;
    update(data: ArrayBufferView): Buffer;
    final(): Buffer;
    final(encoding: BufferEncoding): string;
    setAutoPadding(on?: boolean): this;
    setAAD(data: ArrayBufferView | string, options?: { plaintextLength?: number; encoding?: BufferEncoding }): this;
    getAuthTag(): Buffer;
  }
  export interface Decipheriv extends Omit<Cipheriv, "getAuthTag"> { setAuthTag(tag: string | ArrayBufferView, encoding?: BufferEncoding): this }
  type CipherKey = string | ArrayBuffer | ArrayBufferView | KeyObject;
  export function createCipheriv(algorithm: string, key: CipherKey, iv: string | ArrayBuffer | ArrayBufferView | null, options?: { authTagLength?: number; [option: string]: any }): Cipheriv;
  export function createDecipheriv(algorithm: string, key: CipherKey, iv: string | ArrayBuffer | ArrayBufferView | null, options?: { authTagLength?: number; [option: string]: any }): Decipheriv;
  export function getCiphers(): string[];
  export function getCipherInfo(name: string, options?: { keyLength?: number; ivLength?: number }): { name: string; mode: string; keyLength: number; ivLength?: number; blockSize?: number } | undefined;
  export function getCurves(): string[];
  export interface Sign extends Writable { update(data: BinaryLike, encoding?: BufferEncoding): this; sign(key: KeyInput): Buffer; sign(key: KeyInput, encoding: BufferEncoding): string }
  export interface Verify extends Writable { update(data: BinaryLike, encoding?: BufferEncoding): this; verify(key: KeyInput, signature: string | ArrayBufferView, encoding?: BufferEncoding): boolean }
  export function createSign(algorithm: string): Sign;
  export function createVerify(algorithm: string): Verify;
  export function sign(algorithm: string | null | undefined, data: ArrayBufferView, key: KeyInput): Buffer;
  export function verify(algorithm: string | null | undefined, data: ArrayBufferView, key: KeyInput, signature: ArrayBufferView): boolean;
  export function publicEncrypt(key: KeyInput, data: ArrayBufferView): Buffer;
  export function privateDecrypt(key: KeyInput, data: ArrayBufferView): Buffer;
  export function privateEncrypt(key: KeyInput, data: ArrayBufferView): Buffer;
  export function publicDecrypt(key: KeyInput, data: ArrayBufferView): Buffer;
  export interface ECDH {
    generateKeys(): Buffer;
    generateKeys(encoding: BufferEncoding, format?: "compressed" | "uncompressed"): string;
    computeSecret(other: ArrayBufferView): Buffer;
    computeSecret(other: string, encoding: BufferEncoding): Buffer;
    getPrivateKey(): Buffer;
    getPrivateKey(encoding: BufferEncoding): string;
    getPublicKey(): Buffer;
    getPublicKey(encoding: BufferEncoding | null, format?: "compressed" | "uncompressed"): string;
    setPrivateKey(key: ArrayBufferView): void;
    setPrivateKey(key: string, encoding: BufferEncoding): void;
  }
  export function createECDH(curve: string): ECDH;
  export function diffieHellman(options: { privateKey: KeyObject; publicKey: KeyObject }): Buffer;
}
declare module "node:crypto" {
  export * from "crypto";
}
declare module "util" {
  export function inspect(value: any, options?: { [option: string]: any }): string;
  export function format(format?: any, ...values: any[]): string;
  export function isDeepStrictEqual(a: any, b: any): boolean;
  export function promisify(fn: (...args: any[]) => any): (...args: any[]) => Promise<any>;
  export function callbackify(fn: (...args: any[]) => Promise<any>): (...args: any[]) => void;
  export function inherits(constructor: any, superConstructor: any): void;
  export function deprecate<T extends Function>(fn: T, message: string, code?: string): T;
  export function debuglog(section: string): (message: string, ...values: any[]) => void;
  export function stripVTControlCharacters(text: string): string;
  export function styleText(format: string | string[], text: string): string;
  export const types: { [name: string]: (value: any) => boolean };
  const encoder: typeof TextEncoder;
  const decoder: typeof TextDecoder;
  export { encoder as TextEncoder, decoder as TextDecoder };
}
declare module "node:util" {
  export * from "util";
}
declare module "events" {
  type Listener = (...args: any[]) => void;
  class EventEmitter {
    static EventEmitter: typeof EventEmitter;
    static defaultMaxListeners: number;
    static once(emitter: EventEmitter | EventTarget, event: string | symbol, options?: { signal?: AbortSignal }): Promise<any[]>;
    static on(emitter: EventEmitter | EventTarget, event: string | symbol, options?: { signal?: AbortSignal }): AsyncIterableIterator<any[]>;
    constructor(options?: { captureRejections?: boolean });
    on(event: string | symbol, listener: Listener): this;
    addListener(event: string | symbol, listener: Listener): this;
    prependListener(event: string | symbol, listener: Listener): this;
    once(event: string | symbol, listener: Listener): this;
    prependOnceListener(event: string | symbol, listener: Listener): this;
    off(event: string | symbol, listener: Listener): this;
    removeListener(event: string | symbol, listener: Listener): this;
    removeAllListeners(event?: string | symbol): this;
    emit(event: string | symbol, ...args: any[]): boolean;
    listeners(event: string | symbol): Function[];
    rawListeners(event: string | symbol): Function[];
    listenerCount(event: string | symbol): number;
    eventNames(): (string | symbol)[];
    setMaxListeners(count: number): this;
    getMaxListeners(): number;
  }
  namespace EventEmitter {}
  export = EventEmitter;
}
declare module "node:events" {
  import m = require("events");
  export = m;
}
declare module "url" {
  const url: typeof URL;
  const searchParams: typeof URLSearchParams;
  export { url as URL, searchParams as URLSearchParams };
  export function parse(url: string, parseQueryString?: boolean, slashesDenoteHost?: boolean): any;
  export function format(url: any, options?: { auth?: boolean; fragment?: boolean; search?: boolean; unicode?: boolean }): string;
  export function resolve(from: string, to: string): string;
  export function domainToASCII(domain: string): string;
  export function domainToUnicode(domain: string): string;
  export function pathToFileURL(path: string): URL;
  export function fileURLToPath(url: string | URL): string;
  export function urlToHttpOptions(url: URL): any;
}
declare module "node:url" {
  export * from "url";
}
declare module "assert" {
  function assert(value: any, message?: string | Error): asserts value;
  namespace assert {
    class AssertionError extends Error {
      constructor(options: { message?: string; actual?: any; expected?: any; operator?: string });
      actual: any;
      expected: any;
      operator: string;
      code: "ERR_ASSERTION";
    }
    function ok(value: any, message?: string | Error): asserts value;
    function equal(actual: any, expected: any, message?: string | Error): void;
    function notEqual(actual: any, expected: any, message?: string | Error): void;
    function strictEqual(actual: any, expected: any, message?: string | Error): void;
    function notStrictEqual(actual: any, expected: any, message?: string | Error): void;
    function deepEqual(actual: any, expected: any, message?: string | Error): void;
    function notDeepEqual(actual: any, expected: any, message?: string | Error): void;
    function deepStrictEqual(actual: any, expected: any, message?: string | Error): void;
    function notDeepStrictEqual(actual: any, expected: any, message?: string | Error): void;
    function fail(message?: string | Error): never;
    function ifError(value: any): void;
    function match(value: string, pattern: RegExp, message?: string | Error): void;
    function doesNotMatch(value: string, pattern: RegExp, message?: string | Error): void;
    function throws(fn: () => any, error?: any, message?: string | Error): void;
    function doesNotThrow(fn: () => any, error?: any, message?: string | Error): void;
    function rejects(fn: Promise<any> | (() => Promise<any>), error?: any, message?: string | Error): Promise<void>;
    function doesNotReject(fn: Promise<any> | (() => Promise<any>), error?: any, message?: string | Error): Promise<void>;
    const strict: any;
  }
  export = assert;
}
declare module "node:assert" {
  import m = require("assert");
  export = m;
}
declare module "querystring" {
  export function parse(text: string, sep?: string, eq?: string, options?: { maxKeys?: number }): { [key: string]: string | string[] | undefined };
  export function stringify(value?: any, sep?: string, eq?: string): string;
  export function escape(text: string): string;
  export function unescape(text: string): string;
}
declare module "node:querystring" {
  export * from "querystring";
}
declare module "string_decoder" {
  export class StringDecoder {
    constructor(encoding?: BufferEncoding);
    write(bytes: ArrayBufferView): string;
    end(bytes?: ArrayBufferView): string;
  }
}
declare module "node:string_decoder" {
  export * from "string_decoder";
}
declare module "punycode" {
  export function decode(text: string): string;
  export function encode(text: string): string;
  export function toASCII(domain: string): string;
  export function toUnicode(domain: string): string;
}
declare module "node:punycode" {
  export * from "punycode";
}
declare module "buffer" {
  const BufferValue: BufferConstructor;
  type BufferType = Buffer;
  const blob: typeof Blob;
  const file: typeof File;
  export { BufferValue as Buffer, blob as Blob, file as File };
  export function isUtf8(bytes: ArrayBufferView | ArrayBuffer): boolean;
  export function isAscii(bytes: ArrayBufferView | ArrayBuffer): boolean;
}
declare module "node:buffer" {
  export * from "buffer";
}
declare module "timers/promises" {
  export function setTimeout<T = void>(ms?: number, value?: T, options?: { signal?: AbortSignal; ref?: boolean }): Promise<T>;
  export function setImmediate<T = void>(value?: T, options?: { signal?: AbortSignal; ref?: boolean }): Promise<T>;
  export function setInterval<T = void>(ms?: number, value?: T, options?: { signal?: AbortSignal; ref?: boolean }): AsyncIterable<T>;
}
declare module "node:timers/promises" {
  export * from "timers/promises";
}
declare module "stream" {
  import EventEmitter = require("events");
  type Callback = (error?: Error | null) => void;
  type Pipe = Stream | ReadableStream | WritableStream | Iterable<any> | AsyncIterable<any> | ((source: any) => any);
  type FinishedOptions = { error?: boolean; readable?: boolean; writable?: boolean; signal?: AbortSignal };
  class Stream extends EventEmitter {
    pipe<T extends Stream>(destination: T, options?: { end?: boolean }): T;
  }
  interface ReadableOptions {
    highWaterMark?: number;
    encoding?: BufferEncoding;
    objectMode?: boolean;
    emitClose?: boolean;
    autoDestroy?: boolean;
    signal?: AbortSignal;
    construct?(this: any, callback: Callback): void;
    read?(this: any, size: number): void;
    destroy?(this: any, error: Error | null, callback: Callback): void;
  }
  interface WritableOptions {
    highWaterMark?: number;
    decodeStrings?: boolean;
    defaultEncoding?: BufferEncoding;
    objectMode?: boolean;
    emitClose?: boolean;
    autoDestroy?: boolean;
    signal?: AbortSignal;
    construct?(this: any, callback: Callback): void;
    write?(this: any, chunk: any, encoding: BufferEncoding, callback: Callback): void;
    writev?(this: any, chunks: { chunk: any; encoding: BufferEncoding }[], callback: Callback): void;
    final?(this: any, callback: Callback): void;
    destroy?(this: any, error: Error | null, callback: Callback): void;
  }
  interface DuplexOptions extends ReadableOptions, WritableOptions {
    allowHalfOpen?: boolean;
    readableObjectMode?: boolean;
    writableObjectMode?: boolean;
    readableHighWaterMark?: number;
    writableHighWaterMark?: number;
    construct?(this: any, callback: Callback): void;
    destroy?(this: any, error: Error | null, callback: Callback): void;
  }
  interface TransformOptions extends DuplexOptions {
    transform?(this: any, chunk: any, encoding: BufferEncoding, callback: (error?: Error | null, data?: any) => void): void;
    flush?(this: any, callback: (error?: Error | null, data?: any) => void): void;
  }
  type Each<R> = (item: any, options: { signal: AbortSignal }) => R | Promise<R>;
  type EachOptions = { concurrency?: number; signal?: AbortSignal };
  class Readable extends Stream implements AsyncIterable<any> {
    constructor(options?: ReadableOptions);
    static from(items: Iterable<any> | AsyncIterable<any>, options?: ReadableOptions): Readable;
    static fromWeb(stream: ReadableStream, options?: ReadableOptions): Readable;
    static toWeb(stream: Readable): ReadableStream;
    readonly readable: boolean;
    readonly readableEnded: boolean;
    readonly readableFlowing: boolean | null;
    readonly readableLength: number;
    readonly readableObjectMode: boolean;
    readonly destroyed: boolean;
    readonly closed: boolean;
    readonly errored: Error | null;
    _read(size: number): void;
    _destroy(error: Error | null, callback: Callback): void;
    read(size?: number): any;
    setEncoding(encoding: BufferEncoding): this;
    pause(): this;
    resume(): this;
    isPaused(): boolean;
    unpipe(destination?: Stream): this;
    unshift(chunk: any, encoding?: BufferEncoding): void;
    push(chunk: any, encoding?: BufferEncoding): boolean;
    destroy(error?: Error): this;
    map(fn: Each<any>, options?: EachOptions): Readable;
    filter(fn: Each<any>, options?: EachOptions): Readable;
    flatMap(fn: Each<any>, options?: EachOptions): Readable;
    take(count: number): Readable;
    drop(count: number): Readable;
    forEach(fn: Each<void>, options?: EachOptions): Promise<void>;
    toArray(options?: { signal?: AbortSignal }): Promise<any[]>;
    some(fn: Each<any>, options?: EachOptions): Promise<boolean>;
    every(fn: Each<any>, options?: EachOptions): Promise<boolean>;
    find(fn: Each<any>, options?: EachOptions): Promise<any>;
    reduce(fn: (total: any, item: any) => any, initial?: any): Promise<any>;
    [Symbol.asyncIterator](): AsyncIterableIterator<any>;
  }
  class Writable extends Stream {
    constructor(options?: WritableOptions);
    static fromWeb(stream: WritableStream, options?: WritableOptions): Writable;
    static toWeb(stream: Writable): WritableStream;
    readonly writable: boolean;
    readonly writableEnded: boolean;
    readonly writableFinished: boolean;
    readonly writableLength: number;
    readonly writableNeedDrain: boolean;
    readonly destroyed: boolean;
    readonly closed: boolean;
    readonly errored: Error | null;
    _write(chunk: any, encoding: BufferEncoding, callback: Callback): void;
    _final(callback: Callback): void;
    _destroy(error: Error | null, callback: Callback): void;
    write(chunk: any, callback?: Callback): boolean;
    write(chunk: any, encoding: BufferEncoding, callback?: Callback): boolean;
    end(callback?: () => void): this;
    end(chunk: any, callback?: () => void): this;
    end(chunk: any, encoding: BufferEncoding, callback?: () => void): this;
    cork(): void;
    uncork(): void;
    destroy(error?: Error): this;
  }
  interface Duplex extends Writable {}
  class Duplex extends Readable {
    constructor(options?: DuplexOptions);
    static from(source: any): Duplex;
    static fromWeb(pair: { readable: ReadableStream; writable: WritableStream } | ReadableStream, options?: DuplexOptions): Duplex;
    static toWeb(stream: Duplex): any;
  }
  class Transform extends Duplex {
    constructor(options?: TransformOptions);
    _transform(chunk: any, encoding: BufferEncoding, callback: (error?: Error | null, data?: any) => void): void;
    _flush(callback: (error?: Error | null, data?: any) => void): void;
  }
  class PassThrough extends Transform {}
  /** Calls the last argument, a callback, when the data has gone through every stream or one of them failed. */
  function pipeline(...streamsThenCallback: (Pipe | ((error: Error | null) => void))[]): any;
  function finished(stream: Stream | ReadableStream | WritableStream, callback: Callback): () => void;
  function finished(stream: Stream | ReadableStream | WritableStream, options: FinishedOptions, callback: Callback): () => void;
  function compose(...streams: Pipe[]): Duplex;
  function addAbortSignal<T extends Stream>(signal: AbortSignal, stream: T): T;
  function duplexPair(options?: DuplexOptions): [Duplex, Duplex];
  const promises: typeof import("stream/promises");
  namespace Stream {
    export {
      Stream, Readable, Writable, Duplex, Transform, PassThrough, pipeline, finished, compose, addAbortSignal, duplexPair, promises,
      ReadableOptions, WritableOptions, DuplexOptions, TransformOptions,
    };
  }
  export = Stream;
}
declare module "node:stream" {
  import m = require("stream");
  export = m;
}
declare module "stream/promises" {
  import { Stream } from "stream";
  type Pipe = Stream | ReadableStream | WritableStream | Iterable<any> | AsyncIterable<any> | ((source: any) => any);
  export function pipeline(...streams: Pipe[]): Promise<any>;
  export function pipeline(...streamsThenOptions: [Pipe, ...Pipe[], { signal?: AbortSignal; end?: boolean }]): Promise<any>;
  export function finished(stream: Stream | ReadableStream | WritableStream, options?: { error?: boolean; readable?: boolean; writable?: boolean; signal?: AbortSignal; cleanup?: boolean }): Promise<void>;
}
declare module "node:stream/promises" {
  export * from "stream/promises";
}
declare module "stream/consumers" {
  type Source = AsyncIterable<any> | ReadableStream;
  export function arrayBuffer(stream: Source): Promise<ArrayBuffer>;
  export function blob(stream: Source): Promise<Blob>;
  export function buffer(stream: Source): Promise<Buffer>;
  export function bytes(stream: Source): Promise<Uint8Array>;
  export function json(stream: Source): Promise<any>;
  export function text(stream: Source): Promise<string>;
}
declare module "node:stream/consumers" {
  export * from "stream/consumers";
}
declare module "stream/web" {
  const readable: typeof ReadableStream;
  const writable: typeof WritableStream;
  const transform: typeof TransformStream;
  const encoder: typeof TextEncoderStream;
  const decoder: typeof TextDecoderStream;
  const compression: typeof CompressionStream;
  const decompression: typeof DecompressionStream;
  export { readable as ReadableStream, writable as WritableStream, transform as TransformStream, encoder as TextEncoderStream, decoder as TextDecoderStream, compression as CompressionStream, decompression as DecompressionStream };
}
declare module "node:stream/web" {
  export * from "stream/web";
}
declare module "zlib" {
  import { Transform } from "stream";
  export type Input = string | ArrayBuffer | ArrayBufferView;
  export interface ZlibOptions {
    flush?: number;
    finishFlush?: number;
    chunkSize?: number;
    windowBits?: number;
    /** 0 (store) to 9 (smallest). */
    level?: number;
    memLevel?: number;
    strategy?: number;
    dictionary?: ArrayBufferView | ArrayBuffer;
    /** The most bytes of output; more throws `ERR_BUFFER_TOO_LARGE`. */
    maxOutputLength?: number;
  }
  export interface BrotliOptions { flush?: number; finishFlush?: number; chunkSize?: number; params?: { [param: number]: number | boolean }; maxOutputLength?: number }
  type Done = (error: Error | null, result: Buffer) => void;
  interface Convenience<O> { (data: Input, callback: Done): void; (data: Input, options: O, callback: Done): void }
  export interface Zlib extends Transform { readonly bytesWritten: number; close(callback?: () => void): void; flush(kind?: number, callback?: () => void): void }
  export function createGzip(options?: ZlibOptions): Zlib;
  export function createGunzip(options?: ZlibOptions): Zlib;
  export function createDeflate(options?: ZlibOptions): Zlib;
  export function createInflate(options?: ZlibOptions): Zlib;
  export function createDeflateRaw(options?: ZlibOptions): Zlib;
  export function createInflateRaw(options?: ZlibOptions): Zlib;
  export function createUnzip(options?: ZlibOptions): Zlib;
  export function createBrotliCompress(options?: BrotliOptions): Zlib;
  export function createBrotliDecompress(options?: BrotliOptions): Zlib;
  export const gzip: Convenience<ZlibOptions>;
  export const gunzip: Convenience<ZlibOptions>;
  export const deflate: Convenience<ZlibOptions>;
  export const inflate: Convenience<ZlibOptions>;
  export const deflateRaw: Convenience<ZlibOptions>;
  export const inflateRaw: Convenience<ZlibOptions>;
  export const unzip: Convenience<ZlibOptions>;
  export const brotliCompress: Convenience<BrotliOptions>;
  export const brotliDecompress: Convenience<BrotliOptions>;
  export function gzipSync(data: Input, options?: ZlibOptions): Buffer;
  export function gunzipSync(data: Input, options?: ZlibOptions): Buffer;
  export function deflateSync(data: Input, options?: ZlibOptions): Buffer;
  export function inflateSync(data: Input, options?: ZlibOptions): Buffer;
  export function deflateRawSync(data: Input, options?: ZlibOptions): Buffer;
  export function inflateRawSync(data: Input, options?: ZlibOptions): Buffer;
  export function unzipSync(data: Input, options?: ZlibOptions): Buffer;
  export function brotliCompressSync(data: Input, options?: BrotliOptions): Buffer;
  export function brotliDecompressSync(data: Input, options?: BrotliOptions): Buffer;
  export function crc32(data: string | ArrayBufferView, value?: number): number;
  export const constants: { [name: string]: number };
}
declare module "node:zlib" {
  export * from "zlib";
}
declare module "http" {
  import { Readable, Writable } from "stream";
  export type OutgoingHttpHeaders = { [name: string]: string | number | string[] | undefined };
  export type IncomingHttpHeaders = { [name: string]: string | string[] | undefined; "set-cookie"?: string[] };
  export interface RequestOptions {
    protocol?: string;
    host?: string;
    hostname?: string;
    port?: number | string;
    path?: string;
    method?: string;
    headers?: OutgoingHttpHeaders | string[];
    auth?: string;
    timeout?: number;
    signal?: AbortSignal;
    agent?: Agent | boolean;
    setHost?: boolean;
  }
  export class Agent {
    constructor(options?: { keepAlive?: boolean; maxSockets?: number; timeout?: number; [option: string]: any });
    destroy(): void;
  }
  export class IncomingMessage extends Readable {
    readonly headers: IncomingHttpHeaders;
    readonly headersDistinct: { [name: string]: string[] | undefined };
    readonly rawHeaders: string[];
    readonly httpVersion: string;
    readonly statusCode?: number;
    readonly statusMessage?: string;
    readonly complete: boolean;
    readonly trailers: { [name: string]: string | undefined };
    setTimeout(ms: number, callback?: () => void): this;
  }
  export class OutgoingMessage extends Writable {
    readonly headersSent: boolean;
    setHeader(name: string, value: string | number | readonly string[]): this;
    getHeader(name: string): string | number | string[] | undefined;
    getHeaders(): OutgoingHttpHeaders;
    getHeaderNames(): string[];
    hasHeader(name: string): boolean;
    removeHeader(name: string): void;
    flushHeaders(): void;
  }
  export class ClientRequest extends OutgoingMessage {
    readonly method: string;
    readonly path: string;
    readonly host: string;
    readonly protocol: string;
    abort(): void;
    setTimeout(ms: number, callback?: () => void): this;
    setNoDelay(on?: boolean): void;
    setSocketKeepAlive(on?: boolean, delay?: number): void;
  }
  type Answered = (response: IncomingMessage) => void;
  export function request(options: RequestOptions | string | URL, callback?: Answered): ClientRequest;
  export function request(url: string | URL, options: RequestOptions, callback?: Answered): ClientRequest;
  export function get(options: RequestOptions | string | URL, callback?: Answered): ClientRequest;
  export function get(url: string | URL, options: RequestOptions, callback?: Answered): ClientRequest;
  export let globalAgent: Agent;
  export const METHODS: string[];
  export const STATUS_CODES: { [status: number]: string | undefined };
  export const maxHeaderSize: number;
  export function validateHeaderName(name: string): void;
  export function validateHeaderValue(name: string, value: string): void;
}
declare module "node:http" {
  export * from "http";
}
declare module "https" {
  import * as http from "http";
  export type RequestOptions = http.RequestOptions;
  export class Agent extends http.Agent {}
  type Answered = (response: http.IncomingMessage) => void;
  export function request(options: RequestOptions | string | URL, callback?: Answered): http.ClientRequest;
  export function request(url: string | URL, options: RequestOptions, callback?: Answered): http.ClientRequest;
  export function get(options: RequestOptions | string | URL, callback?: Answered): http.ClientRequest;
  export function get(url: string | URL, options: RequestOptions, callback?: Answered): http.ClientRequest;
  export let globalAgent: Agent;
}
declare module "node:https" {
  export * from "https";
}
declare module "wasi" {
  /**
   * Runs WASI (preview 1) programs, such as a Rust, Go or C command line program compiled to WebAssembly.
   *
   * ```js
   * import { WASI } from "node:wasi"
   * const program = new WebAssembly.Module(readFileSync(__hooks + "/shout.wasm"))
   * const { status, stdout } = WASI.run(program, { input: "hello", encoding: "utf8" })
   * ```
   */
  export class WASI {
    constructor(options: { version: "unstable" | "preview1"; args?: string[]; env?: { [name: string]: string | undefined }; preopens?: { [guest: string]: string }; returnOnExit?: boolean; stdin?: number; stdout?: number; stderr?: number });
    readonly wasiImport: { [name: string]: Function };
    getImportObject(): WebAssembly.Imports;
    start(instance: WebAssembly.Instance): number;
    initialize(instance: WebAssembly.Instance): void;
    /** Runs a program to its end with `input` as its standard input, and returns what it wrote. PocketOne's own. */
    static run(module: WebAssembly.Module, options: RunOptions & { encoding: BufferEncoding }): RunResult<string>;
    static run(module: WebAssembly.Module, options?: RunOptions): RunResult<Buffer>;
  }
  interface RunOptions {
    /** The program's arguments, its own name first. */
    args?: string[];
    env?: { [name: string]: string | undefined };
    /** Folders the program can use, by the name it sees. */
    preopens?: { [guest: string]: string };
    input?: string | ArrayBuffer | ArrayBufferView;
  }
  interface RunResult<T> { status: number; stdout: T; stderr: T }
}
declare module "node:wasi" {
  export * from "wasi";
}
/**
 * A WASI program: a command line program compiled to WebAssembly. `run` and `runJSON` run it with an input and give what
 * it prints; each call has new, empty memory. A `.wasm` file that isn't a program gives its own exports instead: load
 * those with `import * as lib` or `require()`.
 *
 * ```ts
 * import { run } from "./markdown.wasm"
 * const html = run("# Hello")
 * ```
 */
declare module "*.wasm" {
  /**
   * Runs the program with `input` as its standard input and returns its standard output. `fn` is its first argument,
   * "run" unless you give another. An exit status other than 0 throws an error with `status`, `stdout` and `stderr`.
   */
  export function run(input?: string | ArrayBuffer | ArrayBufferView, fn?: string): string;
  /** The same with JSON both ways. */
  export function runJSON<T = any>(input?: any, fn?: string): T;
  /** The compiled program, for `WASI.run` with options of your own. */
  export const module: WebAssembly.Module;
  const file: any;
  export default file;
}
declare module "module" {
  export function createRequire(from: string | URL): typeof require;
  export function isBuiltin(name: string): boolean;
  export const builtinModules: string[];
}
declare module "node:module" {
  export * from "module";
}
