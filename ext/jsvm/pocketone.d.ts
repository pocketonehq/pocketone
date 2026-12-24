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
  subarray(start?: number, end?: number): Buffer;
  slice(start?: number, end?: number): Buffer;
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
}
/** Random values. For hashes and HMAC, `import crypto from "crypto"`. @group PocketOne */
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
  readonly userAgent: string;
}
/** @group PocketOne */
declare var navigator: Navigator;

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
  import { PathLike, WriteOptions, Stats, Dirent, CopyOptionsAsync } from "fs";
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
  export function writeFile(path: PathLike, data: string | ArrayBufferView, options?: WriteOptions): Promise<void>;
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
  export type BinaryLike = string | ArrayBufferView;
  export type Digest = "hex" | "base64" | "base64url" | "latin1" | "binary";
  export interface Hash {
    update(data: string, encoding: BufferEncoding): this;
    update(data: BinaryLike): this;
    digest(): Buffer;
    digest(encoding: Digest): string;
    copy(): Hash;
  }
  export interface Hmac {
    update(data: string, encoding: BufferEncoding): this;
    update(data: BinaryLike): this;
    digest(): Buffer;
    digest(encoding: Digest): string;
  }
  export function createHash(algorithm: string): Hash;
  export function createHmac(algorithm: string, key: BinaryLike | ArrayBuffer): Hmac;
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
    static once(emitter: EventEmitter | EventTarget, event: string | symbol): Promise<any[]>;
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
  export { BufferValue as Buffer };
  export function isUtf8(bytes: ArrayBufferView | ArrayBuffer): boolean;
  export function isAscii(bytes: ArrayBufferView | ArrayBuffer): boolean;
}
declare module "node:buffer" {
  export * from "buffer";
}
declare module "timers/promises" {
  export function setTimeout<T = void>(ms?: number, value?: T): Promise<T>;
  export function setImmediate<T = void>(value?: T): Promise<T>;
  export function setInterval<T = void>(ms?: number, value?: T): AsyncIterable<T>;
}
declare module "node:timers/promises" {
  export * from "timers/promises";
}
