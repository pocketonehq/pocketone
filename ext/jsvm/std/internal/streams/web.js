// web-streams-polyfill 4.5.1 (MIT licence, see std/LICENSE), its TypeScript source bundled by esbuild, without the assertions.
"use strict"
// src/utils.ts
function noop() {
  return void 0;
}

// src/stub/assert.ts
var unexpected = noop;

// src/lib/helpers/miscellaneous.ts
function typeIsObject(x) {
  return typeof x === "object" && x !== null || typeof x === "function";
}
var rethrowAssertionErrorRejection = false ? (e) => {
  if (e && e instanceof AssertionError) {
    setTimeout(() => {
      throw e;
    }, 0);
  }
  return null;
} : () => null;
function setFunctionName(fn, name) {
  try {
    Object.defineProperty(fn, "name", {
      value: name,
      configurable: true
    });
  } catch {
  }
}

// src/lib/helpers/webidl.ts
var originalPromise = Promise;
var originalPromiseResolve = Promise.resolve.bind(originalPromise);
var originalPromiseThen = Promise.prototype.then;
var originalPromiseReject = Promise.reject.bind(originalPromise);
var promiseResolve = originalPromiseResolve;
function newPromise(executor) {
  return new originalPromise(executor);
}
function promiseResolvedWith(value) {
  if (!typeIsObject(value)) {
    return originalPromiseResolve(value);
  }
  return newPromise((resolve) => resolve(value));
}
function promiseRejectedWith(reason) {
  return originalPromiseReject(reason);
}
function PerformPromiseThen(promise, onFulfilled, onRejected) {
  return originalPromiseThen.call(promise, onFulfilled, onRejected);
}
function uponPromise(promise, onFulfilled, onRejected) {
  if (false) {
    PerformPromiseThen(
      PerformPromiseThen(promise, onFulfilled, onRejected),
      void 0,
      rethrowAssertionErrorRejection
    );
  } else {
    PerformPromiseThen(promise, onFulfilled, onRejected);
  }
}
function uponFulfillment(promise, onFulfilled) {
  uponPromise(promise, onFulfilled, rethrowAssertionErrorRejection);
}
function uponRejection(promise, onRejected) {
  uponPromise(promise, void 0, onRejected);
}
function transformPromiseWith(promise, fulfillmentHandler, rejectionHandler) {
  return PerformPromiseThen(promise, fulfillmentHandler, rejectionHandler);
}
function setPromiseIsHandledToTrue(promise) {
  PerformPromiseThen(promise, void 0, rethrowAssertionErrorRejection);
}
var _queueMicrotask = (callback) => {
  if (typeof queueMicrotask === "function") {
    _queueMicrotask = queueMicrotask;
  } else {
    const resolvedPromise2 = promiseResolvedWith(void 0);
    _queueMicrotask = (cb) => PerformPromiseThen(resolvedPromise2, cb);
  }
  return _queueMicrotask(callback);
};
function reflectCall(F, V, args) {
  if (typeof F !== "function") {
    throw new TypeError("Argument is not a function");
  }
  return Function.prototype.apply.call(F, V, args);
}
function promiseCall(F, V, args) {
  try {
    return promiseResolvedWith(reflectCall(F, V, args));
  } catch (value) {
    return promiseRejectedWith(value);
  }
}

// src/lib/simple-queue.ts
var QUEUE_MAX_ARRAY_SIZE = 16384;
var EMPTY_NODE = {
  _elements: [],
  _next: void 0
};
var SimpleQueue = class {
  constructor() {
    this._cursor = 0;
    this._size = 0;
    this._front = EMPTY_NODE;
    this._back = EMPTY_NODE;
    this._cursor = 0;
    this._size = 0;
  }
  get length() {
    return this._size;
  }
  // For exception safety, this method is structured in order:
  // 1. Read state
  // 2. Calculate required state mutations
  // 3. Perform state mutations
  push(element) {
    if (this._back === EMPTY_NODE) {
      const node = {
        _elements: [element],
        _next: void 0
      };
      this._front = node;
      this._back = node;
      this._cursor = 0;
      this._size = 1;
      return;
    }
    const oldBack = this._back;
    let newBack = oldBack;
    if (oldBack._elements.length === QUEUE_MAX_ARRAY_SIZE - 1) {
      newBack = {
        _elements: [],
        _next: void 0
      };
    }
    oldBack._elements.push(element);
    if (newBack !== oldBack) {
      this._back = newBack;
      oldBack._next = newBack;
    }
    ++this._size;
  }
  // Like push(), shift() follows the read -> calculate -> mutate pattern for
  // exception safety.
  shift() {
    const oldFront = this._front;
    let newFront = oldFront;
    const oldCursor = this._cursor;
    let newCursor = oldCursor + 1;
    const elements = oldFront._elements;
    const element = elements[oldCursor];
    if (newCursor === QUEUE_MAX_ARRAY_SIZE) {
      newFront = oldFront._next;
      newCursor = 0;
    }
    --this._size;
    this._cursor = newCursor;
    if (oldFront !== newFront) {
      this._front = newFront;
    }
    elements[oldCursor] = void 0;
    return element;
  }
  // The tricky thing about forEach() is that it can be called
  // re-entrantly. The queue may be mutated inside the callback. It is easy to
  // see that push() within the callback has no negative effects since the end
  // of the queue is checked for on every iteration. If shift() is called
  // repeatedly within the callback then the next iteration may return an
  // element that has been removed. In this case the callback will be called
  // with undefined values until we either "catch up" with elements that still
  // exist or reach the back of the queue.
  forEach(callback) {
    let i = this._cursor;
    let node = this._front;
    let elements = node._elements;
    while (i !== elements.length || node._next !== void 0) {
      if (i === elements.length) {
        node = node._next;
        elements = node._elements;
        i = 0;
        if (elements.length === 0) {
          break;
        }
      }
      callback(elements[i]);
      ++i;
    }
  }
  // Return the element that would be returned if shift() was called now,
  // without modifying the queue.
  peek() {
    const front = this._front;
    const cursor = this._cursor;
    return front._elements[cursor];
  }
};

// src/lib/abstract-ops/internal-methods.ts
var AbortSteps = /* @__PURE__ */ Symbol("[[AbortSteps]]");
var ErrorSteps = /* @__PURE__ */ Symbol("[[ErrorSteps]]");
var CancelSteps = /* @__PURE__ */ Symbol("[[CancelSteps]]");
var PullSteps = /* @__PURE__ */ Symbol("[[PullSteps]]");
var CanPullSyncSteps = /* @__PURE__ */ Symbol("[[CanPullSyncSteps]]");
var ReleaseSteps = /* @__PURE__ */ Symbol("[[ReleaseSteps]]");

// src/lib/readable-stream/generic-reader.ts
function ReadableStreamReaderGenericInitialize(reader, stream) {
  reader._ownerReadableStream = stream;
  stream._reader = reader;
  readerClosedPromiseReset(reader);
  reader._stateChangeListener = void 0;
}
function ReadableStreamReaderGenericCancel(reader, reason) {
  const stream = reader._ownerReadableStream;
  return ReadableStreamCancel(stream, reason);
}
function ReadableStreamReaderGenericRelease(reader) {
  const stream = reader._ownerReadableStream;
  if (stream._state === "readable") {
    if (reader._closedPromise !== void 0) {
      const e = readerReleasedException();
      readerClosedPromiseReject(reader, e);
    } else {
    }
  } else {
    readerClosedPromiseReset(reader);
  }
  stream._readableStreamController[ReleaseSteps]();
  stream._reader = void 0;
  reader._ownerReadableStream = void 0;
  reader._stateChangeListener = void 0;
}
function readerSetStateChangeListener(reader, listener) {
  reader._stateChangeListener = listener;
}
function readerRunStateChangeListener(reader) {
  const listener = reader._stateChangeListener;
  if (listener !== void 0) {
    reader._stateChangeListener = void 0;
    listener();
  }
}
function readerLockException(name) {
  return new TypeError(`Cannot ${name} a stream using a released reader`);
}
function readerReleasedException() {
  return new TypeError("Reader was released");
}
function readerClosedPromise(reader) {
  if (reader._closedPromise === void 0) {
    const stream = reader._ownerReadableStream;
    if (stream === void 0) {
      reader._closedPromise = promiseRejectedWith(readerReleasedException());
      setPromiseIsHandledToTrue(reader._closedPromise);
    } else {
      switch (stream._state) {
        case "readable":
          reader._closedPromise = newPromise((resolve, reject) => {
            reader._closedPromise_resolve = resolve;
            reader._closedPromise_reject = reject;
          });
          break;
        case "closed":
          reader._closedPromise = promiseResolve(void 0);
          break;
        case "errored":
          reader._closedPromise = promiseRejectedWith(stream._storedError);
          setPromiseIsHandledToTrue(reader._closedPromise);
          break;
      }
    }
  }
  return reader._closedPromise;
}
function readerClosedPromiseReject(reader, reason) {
  if (reader._closedPromise_reject === void 0) {
    return;
  }
  setPromiseIsHandledToTrue(reader._closedPromise);
  reader._closedPromise_reject(reason);
  reader._closedPromise_resolve = void 0;
  reader._closedPromise_reject = void 0;
}
function readerClosedPromiseReset(reader) {
  reader._closedPromise = void 0;
  reader._closedPromise_resolve = void 0;
  reader._closedPromise_reject = void 0;
}
function readerClosedPromiseResolve(reader) {
  if (reader._closedPromise_resolve === void 0) {
    return;
  }
  reader._closedPromise_resolve(void 0);
  reader._closedPromise_resolve = void 0;
  reader._closedPromise_reject = void 0;
}

// src/stub/number-isfinite.ts
var NumberIsFinite = Number.isFinite || function(x) {
  return typeof x === "number" && isFinite(x);
};
var number_isfinite_default = NumberIsFinite;

// src/stub/math-trunc.ts
var MathTrunc = Math.trunc || function(v) {
  return v < 0 ? Math.ceil(v) : Math.floor(v);
};
var math_trunc_default = MathTrunc;

// src/lib/validators/basic.ts
function isDictionary(x) {
  return typeof x === "object" || typeof x === "function";
}
function assertDictionary(obj, context) {
  if (obj !== void 0 && !isDictionary(obj)) {
    throw new TypeError(`${context} is not an object.`);
  }
}
function assertFunction(x, context) {
  if (typeof x !== "function") {
    throw new TypeError(`${context} is not a function.`);
  }
}
function isObject(x) {
  return typeof x === "object" && x !== null || typeof x === "function";
}
function assertObject(x, context) {
  if (!isObject(x)) {
    throw new TypeError(`${context} is not an object.`);
  }
}
function assertRequiredArgument(x, position, context) {
  if (x === void 0) {
    throw new TypeError(`Parameter ${position} is required in '${context}'.`);
  }
}
function assertRequiredField(x, field, context) {
  if (x === void 0) {
    throw new TypeError(`${field} is required in '${context}'.`);
  }
}
function convertUnrestrictedDouble(value) {
  return Number(value);
}
function censorNegativeZero(x) {
  return x === 0 ? 0 : x;
}
function integerPart(x) {
  return censorNegativeZero(math_trunc_default(x));
}
function convertUnsignedLongLongWithEnforceRange(value, context) {
  const lowerBound = 0;
  const upperBound = Number.MAX_SAFE_INTEGER;
  let x = Number(value);
  x = censorNegativeZero(x);
  if (!number_isfinite_default(x)) {
    throw new TypeError(`${context} is not a finite number`);
  }
  x = integerPart(x);
  if (x < lowerBound || x > upperBound) {
    throw new TypeError(`${context} is outside the accepted range of ${lowerBound} to ${upperBound}, inclusive`);
  }
  if (!number_isfinite_default(x) || x === 0) {
    return 0;
  }
  return x;
}

// src/lib/validators/readable-stream.ts
function assertReadableStream(x, context) {
  if (!IsReadableStream(x)) {
    throw new TypeError(`${context} is not a ReadableStream.`);
  }
}

// src/lib/readable-stream/default-reader.ts
function AcquireReadableStreamDefaultReader(stream) {
  return new ReadableStreamDefaultReader(stream);
}
function ReadableStreamAddReadRequest(stream, readRequest) {
  stream._reader._readRequests.push(readRequest);
}
function ReadableStreamFulfillReadRequest(stream, chunk, done) {
  const reader = stream._reader;
  const readRequest = reader._readRequests.shift();
  if (done) {
    readRequest._closeSteps();
  } else {
    readRequest._chunkSteps(chunk);
  }
}
function ReadableStreamGetNumReadRequests(stream) {
  return stream._reader._readRequests.length;
}
function ReadableStreamHasDefaultReader(stream) {
  const reader = stream._reader;
  if (reader === void 0) {
    return false;
  }
  if (!IsReadableStreamDefaultReader(reader)) {
    return false;
  }
  return true;
}
var ReadableStreamDefaultReader = class {
  constructor(stream) {
    assertRequiredArgument(stream, 1, "ReadableStreamDefaultReader");
    assertReadableStream(stream, "First parameter");
    if (IsReadableStreamLocked(stream)) {
      throw new TypeError("This stream has already been locked for exclusive reading by another reader");
    }
    ReadableStreamReaderGenericInitialize(this, stream);
    this._readRequests = new SimpleQueue();
  }
  /**
   * Returns a promise that will be fulfilled when the stream becomes closed,
   * or rejected if the stream ever errors or the reader's lock is released before the stream finishes closing.
   */
  get closed() {
    if (!IsReadableStreamDefaultReader(this)) {
      return promiseRejectedWith(defaultReaderBrandCheckException("closed"));
    }
    return readerClosedPromise(this);
  }
  /**
   * If the reader is active, behaves the same as {@link ReadableStream.cancel | stream.cancel(reason)}.
   */
  cancel(reason = void 0) {
    if (!IsReadableStreamDefaultReader(this)) {
      return promiseRejectedWith(defaultReaderBrandCheckException("cancel"));
    }
    if (this._ownerReadableStream === void 0) {
      return promiseRejectedWith(readerLockException("cancel"));
    }
    return ReadableStreamReaderGenericCancel(this, reason);
  }
  /**
   * Returns a promise that allows access to the next chunk from the stream's internal queue, if available.
   *
   * If reading a chunk causes the queue to become empty, more data will be pulled from the underlying source.
   */
  read() {
    if (!IsReadableStreamDefaultReader(this)) {
      return promiseRejectedWith(defaultReaderBrandCheckException("read"));
    }
    if (this._ownerReadableStream === void 0) {
      return promiseRejectedWith(readerLockException("read from"));
    }
    const readRequest = ReadableStreamDefaultReaderCanReadSync(this) ? new SyncDefaultReadRequest() : new DefaultReadRequest();
    ReadableStreamDefaultReaderRead(this, readRequest);
    return readRequest._promise;
  }
  /**
   * Releases the reader's lock on the corresponding stream. After the lock is released, the reader is no longer active.
   * If the associated stream is errored when the lock is released, the reader will appear errored in the same way
   * from now on; otherwise, the reader will appear closed.
   *
   * A reader's lock cannot be released while it still has a pending read request, i.e., if a promise returned by
   * the reader's {@link ReadableStreamDefaultReader.read | read()} method has not yet been settled. Attempting to
   * do so will throw a `TypeError` and leave the reader locked to the stream.
   */
  releaseLock() {
    if (!IsReadableStreamDefaultReader(this)) {
      throw defaultReaderBrandCheckException("releaseLock");
    }
    if (this._ownerReadableStream === void 0) {
      return;
    }
    ReadableStreamDefaultReaderRelease(this);
  }
};
Object.defineProperties(ReadableStreamDefaultReader.prototype, {
  cancel: { enumerable: true },
  read: { enumerable: true },
  releaseLock: { enumerable: true },
  closed: { enumerable: true }
});
setFunctionName(ReadableStreamDefaultReader.prototype.cancel, "cancel");
setFunctionName(ReadableStreamDefaultReader.prototype.read, "read");
setFunctionName(ReadableStreamDefaultReader.prototype.releaseLock, "releaseLock");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableStreamDefaultReader.prototype, Symbol.toStringTag, {
    value: "ReadableStreamDefaultReader",
    configurable: true
  });
}
var DefaultReadRequest = class {
  constructor() {
    this._promise = newPromise((resolve, reject) => {
      this._resolvePromise = resolve;
      this._rejectPromise = reject;
    });
  }
  _chunkSteps(chunk) {
    this._resolvePromise({ value: chunk, done: false });
  }
  _closeSteps() {
    this._resolvePromise({ value: void 0, done: true });
  }
  _errorSteps(e) {
    this._rejectPromise(e);
  }
};
var SyncDefaultReadRequest = class {
  constructor() {
    this._promise = void 0;
  }
  _chunkSteps(chunk) {
    this._promise = promiseResolve({ value: chunk, done: false });
  }
  _closeSteps() {
    this._promise = promiseResolve({ value: void 0, done: true });
  }
  _errorSteps(e) {
    this._promise = promiseRejectedWith(e);
  }
};
function IsReadableStreamDefaultReader(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_readRequests")) {
    return false;
  }
  return x instanceof ReadableStreamDefaultReader;
}
function ReadableStreamDefaultReaderRead(reader, readRequest) {
  const stream = reader._ownerReadableStream;
  stream._disturbed = true;
  if (stream._state === "closed") {
    readRequest._closeSteps();
  } else if (stream._state === "errored") {
    readRequest._errorSteps(stream._storedError);
  } else {
    stream._readableStreamController[PullSteps](readRequest);
  }
}
function ReadableStreamDefaultReaderCanReadSync(reader) {
  const stream = reader._ownerReadableStream;
  if (stream._state === "closed") {
    return true;
  } else if (stream._state === "errored") {
    return true;
  } else {
    return stream._readableStreamController[CanPullSyncSteps]();
  }
}
function ReadableStreamDefaultReaderRelease(reader) {
  ReadableStreamReaderGenericRelease(reader);
  const e = readerReleasedException();
  ReadableStreamDefaultReaderErrorReadRequests(reader, e);
}
function ReadableStreamDefaultReaderErrorReadRequests(reader, e) {
  const readRequests = reader._readRequests;
  reader._readRequests = new SimpleQueue();
  readRequests.forEach((readRequest) => {
    readRequest._errorSteps(e);
  });
}
function defaultReaderBrandCheckException(name) {
  return new TypeError(`ReadableStreamDefaultReader.prototype.${name} can only be used on a ReadableStreamDefaultReader`);
}

// src/lib/abstract-ops/ecmascript.ts
function CreateArrayFromList(elements) {
  return elements.slice();
}
function CanCopyDataBlockBytes(toBuffer, toIndex, fromBuffer, fromIndex, count) {
  return toBuffer !== fromBuffer && !IsDetachedBuffer(toBuffer) && !IsDetachedBuffer(fromBuffer) && toIndex + count <= toBuffer.byteLength && fromIndex + count <= fromBuffer.byteLength;
}
function CopyDataBlockBytes(dest, destOffset, src, srcOffset, n) {
  new Uint8Array(dest).set(new Uint8Array(src, srcOffset, n), destOffset);
}
var TransferArrayBuffer = (O) => {
  if (typeof O.transfer === "function") {
    TransferArrayBuffer = (buffer) => buffer.transfer();
  } else if (typeof structuredClone === "function") {
    TransferArrayBuffer = (buffer) => structuredClone(buffer, { transfer: [buffer] });
  } else {
    TransferArrayBuffer = (buffer) => buffer;
  }
  return TransferArrayBuffer(O);
};
function CanTransferArrayBuffer(O) {
  return !IsDetachedBuffer(O);
}
var IsDetachedBuffer = (O) => {
  if (typeof O.detached === "boolean") {
    IsDetachedBuffer = (buffer) => buffer.detached;
  } else {
    IsDetachedBuffer = (buffer) => buffer.byteLength === 0;
  }
  return IsDetachedBuffer(O);
};
function ArrayBufferSlice(buffer, begin, end) {
  if (buffer.slice) {
    return buffer.slice(begin, end);
  }
  const length = end - begin;
  const slice = new ArrayBuffer(length);
  CopyDataBlockBytes(slice, 0, buffer, begin, length);
  return slice;
}
function GetMethod(receiver, prop) {
  const func = receiver[prop];
  if (func === void 0 || func === null) {
    return void 0;
  }
  if (typeof func !== "function") {
    throw new TypeError(`${String(prop)} is not a function`);
  }
  return func;
}
function CreateAsyncFromSyncIterator(syncIteratorRecord) {
  const asyncIterator = {
    // https://tc39.es/ecma262/#sec-%asyncfromsynciteratorprototype%.next
    next() {
      let result;
      try {
        result = IteratorNext(syncIteratorRecord);
      } catch (e) {
        return promiseRejectedWith(e);
      }
      return AsyncFromSyncIteratorContinuation(result);
    },
    // https://tc39.es/ecma262/#sec-%asyncfromsynciteratorprototype%.return
    return(value) {
      let result;
      try {
        const returnMethod = GetMethod(syncIteratorRecord.iterator, "return");
        if (returnMethod === void 0) {
          return promiseResolvedWith({ done: true, value });
        }
        result = reflectCall(returnMethod, syncIteratorRecord.iterator, [value]);
      } catch (e) {
        return promiseRejectedWith(e);
      }
      if (!typeIsObject(result)) {
        return promiseRejectedWith(new TypeError("The iterator.return() method must return an object"));
      }
      return AsyncFromSyncIteratorContinuation(result);
    }
    // Note: throw() is never used by the Streams spec.
  };
  const nextMethod = asyncIterator.next;
  return { iterator: asyncIterator, nextMethod, done: false };
}
var unwrapDone = (value) => ({ done: true, value });
var unwrapNotDone = (value) => ({ done: false, value });
function AsyncFromSyncIteratorContinuation(result) {
  try {
    const done = result.done;
    const value = result.value;
    const valueWrapper = promiseResolve(value);
    return PerformPromiseThen(valueWrapper, done ? unwrapDone : unwrapNotDone);
  } catch (e) {
    return promiseRejectedWith(e);
  }
}
var SymbolAsyncIterator = Symbol.asyncIterator ?? /* @__PURE__ */ Symbol.for?.("Symbol.asyncIterator") ?? "@@asyncIterator";
function GetIterator(obj, hint = "sync", method) {
  if (method === void 0) {
    if (hint === "async") {
      method = GetMethod(obj, SymbolAsyncIterator);
      if (method === void 0) {
        const syncMethod = GetMethod(obj, Symbol.iterator);
        const syncIteratorRecord = GetIterator(obj, "sync", syncMethod);
        return CreateAsyncFromSyncIterator(syncIteratorRecord);
      }
    } else {
      method = GetMethod(obj, Symbol.iterator);
    }
  }
  if (method === void 0) {
    throw new TypeError("The object is not iterable");
  }
  const iterator = reflectCall(method, obj, []);
  if (!typeIsObject(iterator)) {
    throw new TypeError("The iterator method must return an object");
  }
  const nextMethod = iterator.next;
  return { iterator, nextMethod, done: false };
}
function IteratorNext(iteratorRecord) {
  const result = reflectCall(iteratorRecord.nextMethod, iteratorRecord.iterator, []);
  if (!typeIsObject(result)) {
    throw new TypeError("The iterator.next() method must return an object");
  }
  return result;
}

// src/lib/readable-stream/async-iterator.ts
var ReadableStreamAsyncIteratorImpl = class {
  constructor(reader, preventCancel) {
    this._ongoingPromise = void 0;
    this._isFinished = false;
    // Optimization: the iterator is its own read request. Usually only one read is in flight at a time,
    // so we don't need to allocate a new read request for every chunk.
    // The pending read using the iterator as read request.
    this._resolveRead = void 0;
    this._rejectRead = void 0;
    // A chunk that is waiting to be delivered in a microtask.
    this._deliveryPending = false;
    this._deliveryChunk = void 0;
    this._deliveryResolve = void 0;
    this._reader = reader;
    this._preventCancel = preventCancel;
    this._nextStepsCallback = () => this._nextSteps();
    this._readExecutor = (resolve, reject) => {
      this._resolveRead = resolve;
      this._rejectRead = reject;
    };
    this._deliverChunk = () => {
      const resolve = this._deliveryResolve;
      const chunk = this._deliveryChunk;
      this._deliveryPending = false;
      this._deliveryChunk = void 0;
      this._deliveryResolve = void 0;
      resolve({ value: chunk, done: false });
    };
  }
  next() {
    this._ongoingPromise = this._ongoingPromise !== void 0 ? transformPromiseWith(this._ongoingPromise, this._nextStepsCallback, this._nextStepsCallback) : this._nextSteps();
    return this._ongoingPromise;
  }
  return(value) {
    if (this._ongoingPromise === void 0) {
      this._ongoingPromise = this._returnSteps(value);
    } else {
      const returnStepsCallback = () => this._returnSteps(value);
      this._ongoingPromise = transformPromiseWith(this._ongoingPromise, returnStepsCallback, returnStepsCallback);
    }
    return this._ongoingPromise;
  }
  _nextSteps() {
    if (this._isFinished) {
      return promiseResolve({ value: void 0, done: true });
    }
    const reader = this._reader;
    if (this._resolveRead !== void 0 || this._deliveryPending) {
      const readRequest = new AsyncIteratorReadRequest(this);
      ReadableStreamDefaultReaderRead(reader, readRequest);
      return readRequest._promise;
    }
    const promise = newPromise(this._readExecutor);
    ReadableStreamDefaultReaderRead(reader, this);
    return promise;
  }
  _returnSteps(value) {
    if (this._isFinished) {
      return promiseResolve({ value, done: true });
    }
    this._isFinished = true;
    const reader = this._reader;
    if (!this._preventCancel) {
      const result = ReadableStreamReaderGenericCancel(reader, value);
      ReadableStreamReaderGenericRelease(reader);
      return transformPromiseWith(result, () => ({ value, done: true }));
    }
    ReadableStreamReaderGenericRelease(reader);
    return promiseResolvedWith({ value, done: true });
  }
  /** @internal */
  _chunk() {
    this._ongoingPromise = void 0;
  }
  /** @internal */
  _finish() {
    this._ongoingPromise = void 0;
    this._isFinished = true;
    ReadableStreamReaderGenericRelease(this._reader);
  }
  _chunkSteps(chunk) {
    const resolve = this._takeResolveRead();
    this._chunk();
    this._deliveryPending = true;
    this._deliveryChunk = chunk;
    this._deliveryResolve = resolve;
    _queueMicrotask(this._deliverChunk);
  }
  _closeSteps() {
    const resolve = this._takeResolveRead();
    this._finish();
    resolve({ value: void 0, done: true });
  }
  _errorSteps(reason) {
    const reject = this._rejectRead;
    this._resolveRead = void 0;
    this._rejectRead = void 0;
    this._finish();
    reject(reason);
  }
  _takeResolveRead() {
    const resolve = this._resolveRead;
    this._resolveRead = void 0;
    this._rejectRead = void 0;
    return resolve;
  }
};
var AsyncIteratorReadRequest = class {
  constructor(iterator) {
    this._iterator = iterator;
    this._promise = newPromise((resolve, reject) => {
      this._resolvePromise = resolve;
      this._rejectPromise = reject;
    });
  }
  _chunkSteps(chunk) {
    this._iterator._chunk();
    _queueMicrotask(() => this._resolvePromise({ value: chunk, done: false }));
  }
  _closeSteps() {
    this._iterator._finish();
    this._resolvePromise({ value: void 0, done: true });
  }
  _errorSteps(reason) {
    this._iterator._finish();
    this._rejectPromise(reason);
  }
};
var ReadableStreamAsyncIteratorPrototype = {
  next() {
    if (!IsReadableStreamAsyncIterator(this)) {
      return promiseRejectedWith(streamAsyncIteratorBrandCheckException("next"));
    }
    return this._asyncIteratorImpl.next();
  },
  return(value) {
    if (!IsReadableStreamAsyncIterator(this)) {
      return promiseRejectedWith(streamAsyncIteratorBrandCheckException("return"));
    }
    return this._asyncIteratorImpl.return(value);
  },
  // 25.1.3.1 %AsyncIteratorPrototype% [ @@asyncIterator ] ( )
  // https://tc39.github.io/ecma262/#sec-asynciteratorprototype-asynciterator
  [SymbolAsyncIterator]() {
    return this;
  }
};
Object.defineProperty(ReadableStreamAsyncIteratorPrototype, SymbolAsyncIterator, {
  enumerable: false
});
function AcquireReadableStreamAsyncIterator(stream, preventCancel) {
  const reader = AcquireReadableStreamDefaultReader(stream);
  const impl = new ReadableStreamAsyncIteratorImpl(reader, preventCancel);
  const iterator = Object.create(ReadableStreamAsyncIteratorPrototype);
  iterator._asyncIteratorImpl = impl;
  return iterator;
}
function IsReadableStreamAsyncIterator(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_asyncIteratorImpl")) {
    return false;
  }
  try {
    return x._asyncIteratorImpl instanceof ReadableStreamAsyncIteratorImpl;
  } catch {
    return false;
  }
}
function streamAsyncIteratorBrandCheckException(name) {
  return new TypeError(`ReadableStreamAsyncIterator.${name} can only be used on a ReadableSteamAsyncIterator`);
}

// src/stub/number-isnan.ts
var NumberIsNaN = Number.isNaN || function(x) {
  return x !== x;
};
var number_isnan_default = NumberIsNaN;

// src/lib/abstract-ops/miscellaneous.ts
function IsNonNegativeNumber(v) {
  if (typeof v !== "number") {
    return false;
  }
  if (number_isnan_default(v)) {
    return false;
  }
  if (v < 0) {
    return false;
  }
  return true;
}
function CloneAsUint8Array(O) {
  const buffer = ArrayBufferSlice(O.buffer, O.byteOffset, O.byteOffset + O.byteLength);
  return new Uint8Array(buffer);
}

// src/lib/abstract-ops/queue-with-sizes.ts
function DequeueValue(container) {
  const pair = container._queue.shift();
  container._queueTotalSize -= pair.size;
  if (container._queueTotalSize < 0) {
    container._queueTotalSize = 0;
  }
  return pair.value;
}
function EnqueueValueWithSize(container, value, size) {
  if (!IsNonNegativeNumber(size) || size === Infinity) {
    throw new RangeError("Size must be a finite, non-NaN, non-negative number.");
  }
  container._queue.push({ value, size });
  container._queueTotalSize += size;
}
function PeekQueueValue(container) {
  const pair = container._queue.peek();
  return pair.value;
}
function ResetQueue(container) {
  container._queue = new SimpleQueue();
  container._queueTotalSize = 0;
}

// src/stub/number-isinteger.ts
var NumberIsInteger = Number.isInteger || function(value) {
  return typeof value === "number" && isFinite(value) && Math.floor(value) === value;
};
var number_isinteger_default = NumberIsInteger;

// src/lib/helpers/array-buffer-view.ts
function isDataViewConstructor(ctor) {
  return ctor === DataView;
}
function isDataView(view) {
  return isDataViewConstructor(view.constructor);
}
function arrayBufferViewElementSize(ctor) {
  if (isDataViewConstructor(ctor)) {
    return 1;
  }
  return ctor.BYTES_PER_ELEMENT;
}

// src/lib/readable-stream/byte-stream-controller.ts
var ReadableStreamBYOBRequest = class {
  constructor() {
    throw new TypeError("Illegal constructor");
  }
  /**
   * Returns the view for writing in to, or `null` if the BYOB request has already been responded to.
   */
  get view() {
    if (!IsReadableStreamBYOBRequest(this)) {
      throw byobRequestBrandCheckException("view");
    }
    return this._view;
  }
  respond(bytesWritten) {
    if (!IsReadableStreamBYOBRequest(this)) {
      throw byobRequestBrandCheckException("respond");
    }
    assertRequiredArgument(bytesWritten, 1, "respond");
    bytesWritten = convertUnsignedLongLongWithEnforceRange(bytesWritten, "First parameter");
    if (this._associatedReadableByteStreamController === void 0) {
      throw new TypeError("This BYOB request has been invalidated");
    }
    if (IsDetachedBuffer(this._view.buffer)) {
      throw new TypeError(`The BYOB request's buffer has been detached and so cannot be used as a response`);
    }
    ReadableByteStreamControllerRespond(this._associatedReadableByteStreamController, bytesWritten);
  }
  respondWithNewView(view) {
    if (!IsReadableStreamBYOBRequest(this)) {
      throw byobRequestBrandCheckException("respondWithNewView");
    }
    assertRequiredArgument(view, 1, "respondWithNewView");
    if (!ArrayBuffer.isView(view)) {
      throw new TypeError("You can only respond with array buffer views");
    }
    if (this._associatedReadableByteStreamController === void 0) {
      throw new TypeError("This BYOB request has been invalidated");
    }
    if (IsDetachedBuffer(view.buffer)) {
      throw new TypeError("The given view's buffer has been detached and so cannot be used as a response");
    }
    ReadableByteStreamControllerRespondWithNewView(this._associatedReadableByteStreamController, view);
  }
};
Object.defineProperties(ReadableStreamBYOBRequest.prototype, {
  respond: { enumerable: true },
  respondWithNewView: { enumerable: true },
  view: { enumerable: true }
});
setFunctionName(ReadableStreamBYOBRequest.prototype.respond, "respond");
setFunctionName(ReadableStreamBYOBRequest.prototype.respondWithNewView, "respondWithNewView");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableStreamBYOBRequest.prototype, Symbol.toStringTag, {
    value: "ReadableStreamBYOBRequest",
    configurable: true
  });
}
var ReadableByteStreamController = class {
  constructor() {
    throw new TypeError("Illegal constructor");
  }
  /**
   * Returns the current BYOB pull request, or `null` if there isn't one.
   */
  get byobRequest() {
    if (!IsReadableByteStreamController(this)) {
      throw byteStreamControllerBrandCheckException("byobRequest");
    }
    return ReadableByteStreamControllerGetBYOBRequest(this);
  }
  /**
   * Returns the desired size to fill the controlled stream's internal queue. It can be negative, if the queue is
   * over-full. An underlying byte source ought to use this information to determine when and how to apply backpressure.
   */
  get desiredSize() {
    if (!IsReadableByteStreamController(this)) {
      throw byteStreamControllerBrandCheckException("desiredSize");
    }
    return ReadableByteStreamControllerGetDesiredSize(this);
  }
  /**
   * Closes the controlled readable stream. Consumers will still be able to read any previously-enqueued chunks from
   * the stream, but once those are read, the stream will become closed.
   */
  close() {
    if (!IsReadableByteStreamController(this)) {
      throw byteStreamControllerBrandCheckException("close");
    }
    if (this._closeRequested) {
      throw new TypeError("The stream has already been closed; do not close it again!");
    }
    const state = this._controlledReadableByteStream._state;
    if (state !== "readable") {
      throw new TypeError(`The stream (in ${state} state) is not in the readable state and cannot be closed`);
    }
    ReadableByteStreamControllerClose(this);
  }
  enqueue(chunk) {
    if (!IsReadableByteStreamController(this)) {
      throw byteStreamControllerBrandCheckException("enqueue");
    }
    assertRequiredArgument(chunk, 1, "enqueue");
    if (!ArrayBuffer.isView(chunk)) {
      throw new TypeError("chunk must be an array buffer view");
    }
    if (chunk.byteLength === 0) {
      throw new TypeError("chunk must have non-zero byteLength");
    }
    if (chunk.buffer.byteLength === 0) {
      throw new TypeError(`chunk's buffer must have non-zero byteLength`);
    }
    if (this._closeRequested) {
      throw new TypeError("stream is closed or draining");
    }
    const state = this._controlledReadableByteStream._state;
    if (state !== "readable") {
      throw new TypeError(`The stream (in ${state} state) is not in the readable state and cannot be enqueued to`);
    }
    ReadableByteStreamControllerEnqueue(this, chunk);
  }
  /**
   * Errors the controlled readable stream, making all future interactions with it fail with the given error `e`.
   */
  error(e = void 0) {
    if (!IsReadableByteStreamController(this)) {
      throw byteStreamControllerBrandCheckException("error");
    }
    ReadableByteStreamControllerError(this, e);
  }
  /** @internal */
  [CancelSteps](reason) {
    ReadableByteStreamControllerClearPendingPullIntos(this);
    ResetQueue(this);
    const result = this._cancelAlgorithm(reason);
    ReadableByteStreamControllerClearAlgorithms(this);
    return result;
  }
  /** @internal */
  [PullSteps](readRequest) {
    const stream = this._controlledReadableByteStream;
    if (this._queueTotalSize > 0) {
      ReadableByteStreamControllerFillReadRequestFromQueue(this, readRequest);
      return;
    }
    const autoAllocateChunkSize = this._autoAllocateChunkSize;
    if (autoAllocateChunkSize !== void 0) {
      let buffer;
      try {
        buffer = new ArrayBuffer(autoAllocateChunkSize);
      } catch (bufferE) {
        readRequest._errorSteps(bufferE);
        return;
      }
      const pullIntoDescriptor = {
        buffer,
        bufferByteLength: autoAllocateChunkSize,
        byteOffset: 0,
        byteLength: autoAllocateChunkSize,
        bytesFilled: 0,
        minimumFill: 1,
        elementSize: 1,
        viewConstructor: Uint8Array,
        readerType: "default"
      };
      this._pendingPullIntos.push(pullIntoDescriptor);
    }
    ReadableStreamAddReadRequest(stream, readRequest);
    ReadableByteStreamControllerCallPullIfNeeded(this);
  }
  /** @internal */
  [CanPullSyncSteps]() {
    return this._queueTotalSize > 0;
  }
  /** @internal */
  [ReleaseSteps]() {
    if (this._pendingPullIntos.length > 0) {
      const firstPullInto = this._pendingPullIntos.peek();
      firstPullInto.readerType = "none";
      this._pendingPullIntos = new SimpleQueue();
      this._pendingPullIntos.push(firstPullInto);
    }
  }
};
Object.defineProperties(ReadableByteStreamController.prototype, {
  close: { enumerable: true },
  enqueue: { enumerable: true },
  error: { enumerable: true },
  byobRequest: { enumerable: true },
  desiredSize: { enumerable: true }
});
setFunctionName(ReadableByteStreamController.prototype.close, "close");
setFunctionName(ReadableByteStreamController.prototype.enqueue, "enqueue");
setFunctionName(ReadableByteStreamController.prototype.error, "error");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableByteStreamController.prototype, Symbol.toStringTag, {
    value: "ReadableByteStreamController",
    configurable: true
  });
}
function IsReadableByteStreamController(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_controlledReadableByteStream")) {
    return false;
  }
  return x instanceof ReadableByteStreamController;
}
function IsReadableStreamBYOBRequest(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_associatedReadableByteStreamController")) {
    return false;
  }
  return x instanceof ReadableStreamBYOBRequest;
}
function ReadableByteStreamControllerCallPullIfNeeded(controller) {
  const shouldPull = ReadableByteStreamControllerShouldCallPull(controller);
  if (!shouldPull) {
    return;
  }
  if (controller._pulling) {
    controller._pullAgain = true;
    return;
  }
  controller._pulling = true;
  let pullFulfillCallback = controller._pullFulfillCallback;
  let pullRejectCallback = controller._pullRejectCallback;
  if (pullFulfillCallback === void 0) {
    pullFulfillCallback = () => {
      controller._pulling = false;
      if (controller._pullAgain) {
        controller._pullAgain = false;
        ReadableByteStreamControllerCallPullIfNeeded(controller);
      }
      return null;
    };
    pullRejectCallback = (e) => {
      ReadableByteStreamControllerError(controller, e);
      return null;
    };
    controller._pullFulfillCallback = pullFulfillCallback;
    controller._pullRejectCallback = pullRejectCallback;
  }
  const pullPromise = controller._pullAlgorithm();
  uponPromise(
    pullPromise,
    pullFulfillCallback,
    pullRejectCallback
  );
}
function ReadableByteStreamControllerClearPendingPullIntos(controller) {
  ReadableByteStreamControllerInvalidateBYOBRequest(controller);
  controller._pendingPullIntos = new SimpleQueue();
}
function ReadableByteStreamControllerCommitPullIntoDescriptor(stream, pullIntoDescriptor) {
  let done = false;
  if (stream._state === "closed") {
    done = true;
  }
  const filledView = ReadableByteStreamControllerConvertPullIntoDescriptor(pullIntoDescriptor);
  if (pullIntoDescriptor.readerType === "default") {
    ReadableStreamFulfillReadRequest(stream, filledView, done);
  } else {
    ReadableStreamFulfillReadIntoRequest(stream, filledView, done);
  }
}
function ReadableByteStreamControllerCommitPullIntoDescriptors(stream, pullIntoDescriptors) {
  for (let i = 0; i < pullIntoDescriptors.length; ++i) {
    ReadableByteStreamControllerCommitPullIntoDescriptor(stream, pullIntoDescriptors[i]);
  }
}
function ReadableByteStreamControllerConvertPullIntoDescriptor(pullIntoDescriptor) {
  const bytesFilled = pullIntoDescriptor.bytesFilled;
  const elementSize = pullIntoDescriptor.elementSize;
  return new pullIntoDescriptor.viewConstructor(pullIntoDescriptor.buffer, pullIntoDescriptor.byteOffset, bytesFilled / elementSize);
}
function ReadableByteStreamControllerEnqueueChunkToQueue(controller, buffer, byteOffset, byteLength) {
  controller._queue.push({ buffer, byteOffset, byteLength });
  controller._queueTotalSize += byteLength;
}
function ReadableByteStreamControllerEnqueueClonedChunkToQueue(controller, buffer, byteOffset, byteLength) {
  let clonedChunk;
  try {
    clonedChunk = ArrayBufferSlice(buffer, byteOffset, byteOffset + byteLength);
  } catch (cloneE) {
    ReadableByteStreamControllerError(controller, cloneE);
    throw cloneE;
  }
  ReadableByteStreamControllerEnqueueChunkToQueue(controller, clonedChunk, 0, byteLength);
}
function ReadableByteStreamControllerEnqueueDetachedPullIntoToQueue(controller, firstDescriptor) {
  if (firstDescriptor.bytesFilled > 0) {
    ReadableByteStreamControllerEnqueueClonedChunkToQueue(
      controller,
      firstDescriptor.buffer,
      firstDescriptor.byteOffset,
      firstDescriptor.bytesFilled
    );
  }
  ReadableByteStreamControllerShiftPendingPullInto(controller);
}
function ReadableByteStreamControllerFillPullIntoDescriptorFromQueue(controller, pullIntoDescriptor) {
  const maxBytesToCopy = Math.min(
    controller._queueTotalSize,
    pullIntoDescriptor.byteLength - pullIntoDescriptor.bytesFilled
  );
  const maxBytesFilled = pullIntoDescriptor.bytesFilled + maxBytesToCopy;
  let totalBytesToCopyRemaining = maxBytesToCopy;
  let ready = false;
  const remainderBytes = maxBytesFilled % pullIntoDescriptor.elementSize;
  const maxAlignedBytes = maxBytesFilled - remainderBytes;
  if (maxAlignedBytes >= pullIntoDescriptor.minimumFill) {
    totalBytesToCopyRemaining = maxAlignedBytes - pullIntoDescriptor.bytesFilled;
    ready = true;
  }
  const queue = controller._queue;
  while (totalBytesToCopyRemaining > 0) {
    const headOfQueue = queue.peek();
    const bytesToCopy = Math.min(totalBytesToCopyRemaining, headOfQueue.byteLength);
    const destStart = pullIntoDescriptor.byteOffset + pullIntoDescriptor.bytesFilled;
    const descriptorBuffer = pullIntoDescriptor.buffer;
    const queueBuffer = headOfQueue.buffer;
    const queueByteOffset = headOfQueue.byteOffset;
    CopyDataBlockBytes(descriptorBuffer, destStart, queueBuffer, queueByteOffset, bytesToCopy);
    if (headOfQueue.byteLength === bytesToCopy) {
      queue.shift();
    } else {
      headOfQueue.byteOffset += bytesToCopy;
      headOfQueue.byteLength -= bytesToCopy;
    }
    controller._queueTotalSize -= bytesToCopy;
    ReadableByteStreamControllerFillHeadPullIntoDescriptor(controller, bytesToCopy, pullIntoDescriptor);
    totalBytesToCopyRemaining -= bytesToCopy;
  }
  if (!ready) {
  }
  return ready;
}
function ReadableByteStreamControllerFillHeadPullIntoDescriptor(controller, size, pullIntoDescriptor) {
  pullIntoDescriptor.bytesFilled += size;
}
function ReadableByteStreamControllerHandleQueueDrain(controller) {
  if (controller._queueTotalSize === 0 && controller._closeRequested) {
    ReadableByteStreamControllerClearAlgorithms(controller);
    ReadableStreamClose(controller._controlledReadableByteStream);
  } else {
    ReadableByteStreamControllerCallPullIfNeeded(controller);
  }
}
function ReadableByteStreamControllerInvalidateBYOBRequest(controller) {
  if (controller._byobRequest === null) {
    return;
  }
  controller._byobRequest._associatedReadableByteStreamController = void 0;
  controller._byobRequest._view = null;
  controller._byobRequest = null;
}
function ReadableByteStreamControllerProcessPullIntoDescriptorsUsingQueue(controller) {
  const filledPullIntos = [];
  while (controller._pendingPullIntos.length > 0) {
    if (controller._queueTotalSize === 0) {
      break;
    }
    const pullIntoDescriptor = controller._pendingPullIntos.peek();
    if (ReadableByteStreamControllerFillPullIntoDescriptorFromQueue(controller, pullIntoDescriptor)) {
      ReadableByteStreamControllerShiftPendingPullInto(controller);
      filledPullIntos.push(pullIntoDescriptor);
    }
  }
  return filledPullIntos;
}
function ReadableByteStreamControllerProcessReadRequestsUsingQueue(controller) {
  const reader = controller._controlledReadableByteStream._reader;
  while (reader._readRequests.length > 0) {
    if (controller._queueTotalSize === 0) {
      return;
    }
    const readRequest = reader._readRequests.shift();
    ReadableByteStreamControllerFillReadRequestFromQueue(controller, readRequest);
  }
}
function ReadableByteStreamControllerPullInto(controller, view, min, readIntoRequest) {
  const stream = controller._controlledReadableByteStream;
  const ctor = view.constructor;
  const elementSize = arrayBufferViewElementSize(ctor);
  const { byteOffset, byteLength } = view;
  const minimumFill = min * elementSize;
  let buffer;
  try {
    buffer = TransferArrayBuffer(view.buffer);
  } catch (e) {
    readIntoRequest._errorSteps(e);
    return;
  }
  const pullIntoDescriptor = {
    buffer,
    bufferByteLength: buffer.byteLength,
    byteOffset,
    byteLength,
    bytesFilled: 0,
    minimumFill,
    elementSize,
    viewConstructor: ctor,
    readerType: "byob"
  };
  if (controller._pendingPullIntos.length > 0) {
    controller._pendingPullIntos.push(pullIntoDescriptor);
    ReadableStreamAddReadIntoRequest(stream, readIntoRequest);
    return;
  }
  if (stream._state === "closed") {
    const emptyView = new ctor(pullIntoDescriptor.buffer, pullIntoDescriptor.byteOffset, 0);
    readIntoRequest._closeSteps(emptyView);
    return;
  }
  if (controller._queueTotalSize > 0) {
    if (ReadableByteStreamControllerFillPullIntoDescriptorFromQueue(controller, pullIntoDescriptor)) {
      const filledView = ReadableByteStreamControllerConvertPullIntoDescriptor(pullIntoDescriptor);
      ReadableByteStreamControllerHandleQueueDrain(controller);
      readIntoRequest._chunkSteps(filledView);
      return;
    }
    if (controller._closeRequested) {
      const e = new TypeError("Insufficient bytes to fill elements in the given buffer");
      ReadableByteStreamControllerError(controller, e);
      readIntoRequest._errorSteps(e);
      return;
    }
  }
  controller._pendingPullIntos.push(pullIntoDescriptor);
  ReadableStreamAddReadIntoRequest(stream, readIntoRequest);
  ReadableByteStreamControllerCallPullIfNeeded(controller);
}
function ReadableByteStreamControllerCanPullIntoSync(controller, view, min) {
  const stream = controller._controlledReadableByteStream;
  const ctor = view.constructor;
  const elementSize = arrayBufferViewElementSize(ctor);
  const { byteLength } = view;
  const minimumFill = min * elementSize;
  if (controller._pendingPullIntos.length > 0) {
    return false;
  }
  if (stream._state === "closed") {
    return true;
  }
  return controller._queueTotalSize >= minimumFill;
}
function ReadableByteStreamControllerRespondInClosedState(controller, firstDescriptor) {
  if (firstDescriptor.readerType === "none") {
    ReadableByteStreamControllerShiftPendingPullInto(controller);
  }
  const stream = controller._controlledReadableByteStream;
  if (ReadableStreamHasBYOBReader(stream)) {
    const filledPullIntos = [];
    while (filledPullIntos.length < ReadableStreamGetNumReadIntoRequests(stream)) {
      filledPullIntos.push(ReadableByteStreamControllerShiftPendingPullInto(controller));
    }
    ReadableByteStreamControllerCommitPullIntoDescriptors(stream, filledPullIntos);
  }
}
function ReadableByteStreamControllerRespondInReadableState(controller, bytesWritten, pullIntoDescriptor) {
  ReadableByteStreamControllerFillHeadPullIntoDescriptor(controller, bytesWritten, pullIntoDescriptor);
  if (pullIntoDescriptor.readerType === "none") {
    ReadableByteStreamControllerEnqueueDetachedPullIntoToQueue(controller, pullIntoDescriptor);
    const filledPullIntos2 = ReadableByteStreamControllerProcessPullIntoDescriptorsUsingQueue(controller);
    ReadableByteStreamControllerCommitPullIntoDescriptors(controller._controlledReadableByteStream, filledPullIntos2);
    return;
  }
  if (pullIntoDescriptor.bytesFilled < pullIntoDescriptor.minimumFill) {
    return;
  }
  ReadableByteStreamControllerShiftPendingPullInto(controller);
  const remainderSize = pullIntoDescriptor.bytesFilled % pullIntoDescriptor.elementSize;
  if (remainderSize > 0) {
    const end = pullIntoDescriptor.byteOffset + pullIntoDescriptor.bytesFilled;
    ReadableByteStreamControllerEnqueueClonedChunkToQueue(
      controller,
      pullIntoDescriptor.buffer,
      end - remainderSize,
      remainderSize
    );
  }
  pullIntoDescriptor.bytesFilled -= remainderSize;
  const filledPullIntos = ReadableByteStreamControllerProcessPullIntoDescriptorsUsingQueue(controller);
  ReadableByteStreamControllerCommitPullIntoDescriptor(controller._controlledReadableByteStream, pullIntoDescriptor);
  ReadableByteStreamControllerCommitPullIntoDescriptors(controller._controlledReadableByteStream, filledPullIntos);
}
function ReadableByteStreamControllerRespondInternal(controller, bytesWritten) {
  const firstDescriptor = controller._pendingPullIntos.peek();
  ReadableByteStreamControllerInvalidateBYOBRequest(controller);
  const state = controller._controlledReadableByteStream._state;
  if (state === "closed") {
    ReadableByteStreamControllerRespondInClosedState(controller, firstDescriptor);
  } else {
    ReadableByteStreamControllerRespondInReadableState(controller, bytesWritten, firstDescriptor);
  }
  ReadableByteStreamControllerCallPullIfNeeded(controller);
}
function ReadableByteStreamControllerShiftPendingPullInto(controller) {
  const descriptor = controller._pendingPullIntos.shift();
  return descriptor;
}
function ReadableByteStreamControllerShouldCallPull(controller) {
  const stream = controller._controlledReadableByteStream;
  if (stream._state !== "readable") {
    return false;
  }
  if (controller._closeRequested) {
    return false;
  }
  if (!controller._started) {
    return false;
  }
  if (ReadableStreamHasDefaultReader(stream) && ReadableStreamGetNumReadRequests(stream) > 0) {
    return true;
  }
  if (ReadableStreamHasBYOBReader(stream) && ReadableStreamGetNumReadIntoRequests(stream) > 0) {
    return true;
  }
  const desiredSize = ReadableByteStreamControllerGetDesiredSize(controller);
  if (desiredSize > 0) {
    return true;
  }
  return false;
}
function ReadableByteStreamControllerClearAlgorithms(controller) {
  controller._pullAlgorithm = void 0;
  controller._cancelAlgorithm = void 0;
}
function ReadableByteStreamControllerClose(controller) {
  const stream = controller._controlledReadableByteStream;
  if (controller._closeRequested || stream._state !== "readable") {
    return;
  }
  if (controller._queueTotalSize > 0) {
    controller._closeRequested = true;
    return;
  }
  if (controller._pendingPullIntos.length > 0) {
    const firstPendingPullInto = controller._pendingPullIntos.peek();
    if (firstPendingPullInto.bytesFilled % firstPendingPullInto.elementSize !== 0) {
      const e = new TypeError("Insufficient bytes to fill elements in the given buffer");
      ReadableByteStreamControllerError(controller, e);
      throw e;
    }
  }
  ReadableByteStreamControllerClearAlgorithms(controller);
  ReadableStreamClose(stream);
}
function ReadableByteStreamControllerEnqueue(controller, chunk) {
  const stream = controller._controlledReadableByteStream;
  if (controller._closeRequested || stream._state !== "readable") {
    return;
  }
  const { buffer, byteOffset, byteLength } = chunk;
  if (IsDetachedBuffer(buffer)) {
    throw new TypeError("chunk's buffer is detached and so cannot be enqueued");
  }
  const transferredBuffer = TransferArrayBuffer(buffer);
  if (controller._pendingPullIntos.length > 0) {
    const firstPendingPullInto = controller._pendingPullIntos.peek();
    if (IsDetachedBuffer(firstPendingPullInto.buffer)) {
      throw new TypeError("The BYOB request's buffer has been detached and so cannot be filled with an enqueued chunk");
    }
    ReadableByteStreamControllerInvalidateBYOBRequest(controller);
    firstPendingPullInto.buffer = TransferArrayBuffer(firstPendingPullInto.buffer);
    if (firstPendingPullInto.readerType === "none") {
      ReadableByteStreamControllerEnqueueDetachedPullIntoToQueue(controller, firstPendingPullInto);
    }
  }
  if (ReadableStreamHasDefaultReader(stream)) {
    ReadableByteStreamControllerProcessReadRequestsUsingQueue(controller);
    if (ReadableStreamGetNumReadRequests(stream) === 0) {
      ReadableByteStreamControllerEnqueueChunkToQueue(controller, transferredBuffer, byteOffset, byteLength);
    } else {
      if (controller._pendingPullIntos.length > 0) {
        ReadableByteStreamControllerShiftPendingPullInto(controller);
      }
      const transferredView = new Uint8Array(transferredBuffer, byteOffset, byteLength);
      ReadableStreamFulfillReadRequest(stream, transferredView, false);
    }
  } else if (ReadableStreamHasBYOBReader(stream)) {
    ReadableByteStreamControllerEnqueueChunkToQueue(controller, transferredBuffer, byteOffset, byteLength);
    const filledPullIntos = ReadableByteStreamControllerProcessPullIntoDescriptorsUsingQueue(controller);
    ReadableByteStreamControllerCommitPullIntoDescriptors(stream, filledPullIntos);
  } else {
    ReadableByteStreamControllerEnqueueChunkToQueue(controller, transferredBuffer, byteOffset, byteLength);
  }
  ReadableByteStreamControllerCallPullIfNeeded(controller);
}
function ReadableByteStreamControllerError(controller, e) {
  const stream = controller._controlledReadableByteStream;
  if (stream._state !== "readable") {
    return;
  }
  ReadableByteStreamControllerClearPendingPullIntos(controller);
  ResetQueue(controller);
  ReadableByteStreamControllerClearAlgorithms(controller);
  ReadableStreamError(stream, e);
}
function ReadableByteStreamControllerFillReadRequestFromQueue(controller, readRequest) {
  const entry = controller._queue.shift();
  controller._queueTotalSize -= entry.byteLength;
  ReadableByteStreamControllerHandleQueueDrain(controller);
  const view = new Uint8Array(entry.buffer, entry.byteOffset, entry.byteLength);
  readRequest._chunkSteps(view);
}
function ReadableByteStreamControllerGetBYOBRequest(controller) {
  if (controller._byobRequest === null && controller._pendingPullIntos.length > 0) {
    const firstDescriptor = controller._pendingPullIntos.peek();
    const view = new Uint8Array(
      firstDescriptor.buffer,
      firstDescriptor.byteOffset + firstDescriptor.bytesFilled,
      firstDescriptor.byteLength - firstDescriptor.bytesFilled
    );
    const byobRequest = Object.create(ReadableStreamBYOBRequest.prototype);
    SetUpReadableStreamBYOBRequest(byobRequest, controller, view);
    controller._byobRequest = byobRequest;
  }
  return controller._byobRequest;
}
function ReadableByteStreamControllerGetDesiredSize(controller) {
  const state = controller._controlledReadableByteStream._state;
  if (state === "errored") {
    return null;
  }
  if (state === "closed") {
    return 0;
  }
  return controller._strategyHWM - controller._queueTotalSize;
}
function ReadableByteStreamControllerRespond(controller, bytesWritten) {
  const firstDescriptor = controller._pendingPullIntos.peek();
  const state = controller._controlledReadableByteStream._state;
  if (state === "closed") {
    if (bytesWritten !== 0) {
      throw new TypeError("bytesWritten must be 0 when calling respond() on a closed stream");
    }
  } else {
    if (bytesWritten === 0) {
      throw new TypeError("bytesWritten must be greater than 0 when calling respond() on a readable stream");
    }
    if (firstDescriptor.bytesFilled + bytesWritten > firstDescriptor.byteLength) {
      throw new RangeError("bytesWritten out of range");
    }
  }
  firstDescriptor.buffer = TransferArrayBuffer(firstDescriptor.buffer);
  ReadableByteStreamControllerRespondInternal(controller, bytesWritten);
}
function ReadableByteStreamControllerRespondWithNewView(controller, view) {
  const firstDescriptor = controller._pendingPullIntos.peek();
  const state = controller._controlledReadableByteStream._state;
  if (state === "closed") {
    if (view.byteLength !== 0) {
      throw new TypeError("The view's length must be 0 when calling respondWithNewView() on a closed stream");
    }
  } else {
    if (view.byteLength === 0) {
      throw new TypeError("The view's length must be greater than 0 when calling respondWithNewView() on a readable stream");
    }
  }
  if (firstDescriptor.byteOffset + firstDescriptor.bytesFilled !== view.byteOffset) {
    throw new RangeError("The region specified by view does not match byobRequest");
  }
  if (firstDescriptor.bufferByteLength !== view.buffer.byteLength) {
    throw new RangeError("The buffer of view has different capacity than byobRequest");
  }
  if (firstDescriptor.bytesFilled + view.byteLength > firstDescriptor.byteLength) {
    throw new RangeError("The region specified by view is larger than byobRequest");
  }
  const viewByteLength = view.byteLength;
  firstDescriptor.buffer = TransferArrayBuffer(view.buffer);
  ReadableByteStreamControllerRespondInternal(controller, viewByteLength);
}
function SetUpReadableByteStreamController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark, autoAllocateChunkSize) {
  if (autoAllocateChunkSize !== void 0) {
  }
  controller._controlledReadableByteStream = stream;
  controller._pullAgain = false;
  controller._pulling = false;
  controller._pullFulfillCallback = void 0;
  controller._pullRejectCallback = void 0;
  controller._byobRequest = null;
  controller._queue = controller._queueTotalSize = void 0;
  ResetQueue(controller);
  controller._closeRequested = false;
  controller._started = false;
  controller._strategyHWM = highWaterMark;
  controller._pullAlgorithm = pullAlgorithm;
  controller._cancelAlgorithm = cancelAlgorithm;
  controller._autoAllocateChunkSize = autoAllocateChunkSize;
  controller._pendingPullIntos = new SimpleQueue();
  stream._readableStreamController = controller;
  const startResult = startAlgorithm();
  const startFulfillSteps = () => {
    controller._started = true;
    ReadableByteStreamControllerCallPullIfNeeded(controller);
    return null;
  };
  if (!typeIsObject(startResult)) {
    _queueMicrotask(startFulfillSteps);
    return;
  }
  uponPromise(
    promiseResolvedWith(startResult),
    startFulfillSteps,
    (r) => {
      ReadableByteStreamControllerError(controller, r);
      return null;
    }
  );
}
function SetUpReadableByteStreamControllerFromUnderlyingSource(stream, underlyingByteSource, highWaterMark) {
  const controller = Object.create(ReadableByteStreamController.prototype);
  let startAlgorithm;
  let pullAlgorithm;
  let cancelAlgorithm;
  if (underlyingByteSource.start !== void 0) {
    startAlgorithm = () => underlyingByteSource.start(controller);
  } else {
    startAlgorithm = () => void 0;
  }
  if (underlyingByteSource.pull !== void 0) {
    pullAlgorithm = () => underlyingByteSource.pull(controller);
  } else {
    pullAlgorithm = () => promiseResolvedWith(void 0);
  }
  if (underlyingByteSource.cancel !== void 0) {
    cancelAlgorithm = (reason) => underlyingByteSource.cancel(reason);
  } else {
    cancelAlgorithm = () => promiseResolvedWith(void 0);
  }
  const autoAllocateChunkSize = underlyingByteSource.autoAllocateChunkSize;
  if (autoAllocateChunkSize === 0) {
    throw new TypeError("autoAllocateChunkSize must be greater than 0");
  }
  SetUpReadableByteStreamController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark, autoAllocateChunkSize);
}
function SetUpReadableStreamBYOBRequest(request, controller, view) {
  request._associatedReadableByteStreamController = controller;
  request._view = view;
}
function byobRequestBrandCheckException(name) {
  return new TypeError(`ReadableStreamBYOBRequest.prototype.${name} can only be used on a ReadableStreamBYOBRequest`);
}
function byteStreamControllerBrandCheckException(name) {
  return new TypeError(`ReadableByteStreamController.prototype.${name} can only be used on a ReadableByteStreamController`);
}

// src/lib/validators/reader-options.ts
function convertReaderOptions(options, context) {
  assertDictionary(options, context);
  const mode = options?.mode;
  return {
    mode: mode === void 0 ? void 0 : convertReadableStreamReaderMode(mode, `${context} has member 'mode' that`)
  };
}
function convertReadableStreamReaderMode(mode, context) {
  mode = `${mode}`;
  if (mode !== "byob") {
    throw new TypeError(`${context} '${mode}' is not a valid enumeration value for ReadableStreamReaderMode`);
  }
  return mode;
}
function convertByobReadOptions(options, context) {
  assertDictionary(options, context);
  const min = options?.min ?? 1;
  return {
    min: convertUnsignedLongLongWithEnforceRange(
      min,
      `${context} has member 'min' that`
    )
  };
}

// src/lib/readable-stream/byob-reader.ts
function AcquireReadableStreamBYOBReader(stream) {
  return new ReadableStreamBYOBReader(stream);
}
function ReadableStreamAddReadIntoRequest(stream, readIntoRequest) {
  stream._reader._readIntoRequests.push(readIntoRequest);
}
function ReadableStreamFulfillReadIntoRequest(stream, chunk, done) {
  const reader = stream._reader;
  const readIntoRequest = reader._readIntoRequests.shift();
  if (done) {
    readIntoRequest._closeSteps(chunk);
  } else {
    readIntoRequest._chunkSteps(chunk);
  }
}
function ReadableStreamGetNumReadIntoRequests(stream) {
  return stream._reader._readIntoRequests.length;
}
function ReadableStreamHasBYOBReader(stream) {
  const reader = stream._reader;
  if (reader === void 0) {
    return false;
  }
  if (!IsReadableStreamBYOBReader(reader)) {
    return false;
  }
  return true;
}
var ReadableStreamBYOBReader = class {
  constructor(stream) {
    assertRequiredArgument(stream, 1, "ReadableStreamBYOBReader");
    assertReadableStream(stream, "First parameter");
    if (IsReadableStreamLocked(stream)) {
      throw new TypeError("This stream has already been locked for exclusive reading by another reader");
    }
    if (!IsReadableByteStreamController(stream._readableStreamController)) {
      throw new TypeError("Cannot construct a ReadableStreamBYOBReader for a stream not constructed with a byte source");
    }
    ReadableStreamReaderGenericInitialize(this, stream);
    this._readIntoRequests = new SimpleQueue();
  }
  /**
   * Returns a promise that will be fulfilled when the stream becomes closed, or rejected if the stream ever errors or
   * the reader's lock is released before the stream finishes closing.
   */
  get closed() {
    if (!IsReadableStreamBYOBReader(this)) {
      return promiseRejectedWith(byobReaderBrandCheckException("closed"));
    }
    return readerClosedPromise(this);
  }
  /**
   * If the reader is active, behaves the same as {@link ReadableStream.cancel | stream.cancel(reason)}.
   */
  cancel(reason = void 0) {
    if (!IsReadableStreamBYOBReader(this)) {
      return promiseRejectedWith(byobReaderBrandCheckException("cancel"));
    }
    if (this._ownerReadableStream === void 0) {
      return promiseRejectedWith(readerLockException("cancel"));
    }
    return ReadableStreamReaderGenericCancel(this, reason);
  }
  read(view, rawOptions = {}) {
    if (!IsReadableStreamBYOBReader(this)) {
      return promiseRejectedWith(byobReaderBrandCheckException("read"));
    }
    if (!ArrayBuffer.isView(view)) {
      return promiseRejectedWith(new TypeError("view must be an array buffer view"));
    }
    if (view.byteLength === 0) {
      return promiseRejectedWith(new TypeError("view must have non-zero byteLength"));
    }
    if (view.buffer.byteLength === 0) {
      return promiseRejectedWith(new TypeError(`view's buffer must have non-zero byteLength`));
    }
    if (IsDetachedBuffer(view.buffer)) {
      return promiseRejectedWith(new TypeError("view's buffer has been detached"));
    }
    let options;
    try {
      options = convertByobReadOptions(rawOptions, "options");
    } catch (e) {
      return promiseRejectedWith(e);
    }
    const min = options.min;
    if (min === 0) {
      return promiseRejectedWith(new TypeError("options.min must be greater than 0"));
    }
    if (!isDataView(view)) {
      if (min > view.length) {
        return promiseRejectedWith(new RangeError("options.min must be less than or equal to view's length"));
      }
    } else if (min > view.byteLength) {
      return promiseRejectedWith(new RangeError("options.min must be less than or equal to view's byteLength"));
    }
    if (this._ownerReadableStream === void 0) {
      return promiseRejectedWith(readerLockException("read from"));
    }
    const readIntoRequest = ReadableStreamBYOBReaderCanReadSync(this, view, min) ? new SyncByobReadIntoRequest() : new ByobReadIntoRequest();
    ReadableStreamBYOBReaderRead(this, view, min, readIntoRequest);
    return readIntoRequest._promise;
  }
  /**
   * Releases the reader's lock on the corresponding stream. After the lock is released, the reader is no longer active.
   * If the associated stream is errored when the lock is released, the reader will appear errored in the same way
   * from now on; otherwise, the reader will appear closed.
   *
   * A reader's lock cannot be released while it still has a pending read request, i.e., if a promise returned by
   * the reader's {@link ReadableStreamBYOBReader.read | read()} method has not yet been settled. Attempting to
   * do so will throw a `TypeError` and leave the reader locked to the stream.
   */
  releaseLock() {
    if (!IsReadableStreamBYOBReader(this)) {
      throw byobReaderBrandCheckException("releaseLock");
    }
    if (this._ownerReadableStream === void 0) {
      return;
    }
    ReadableStreamBYOBReaderRelease(this);
  }
};
Object.defineProperties(ReadableStreamBYOBReader.prototype, {
  cancel: { enumerable: true },
  read: { enumerable: true },
  releaseLock: { enumerable: true },
  closed: { enumerable: true }
});
setFunctionName(ReadableStreamBYOBReader.prototype.cancel, "cancel");
setFunctionName(ReadableStreamBYOBReader.prototype.read, "read");
setFunctionName(ReadableStreamBYOBReader.prototype.releaseLock, "releaseLock");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableStreamBYOBReader.prototype, Symbol.toStringTag, {
    value: "ReadableStreamBYOBReader",
    configurable: true
  });
}
var ByobReadIntoRequest = class {
  constructor() {
    this._promise = newPromise((resolve, reject) => {
      this._resolvePromise = resolve;
      this._rejectPromise = reject;
    });
  }
  _chunkSteps(chunk) {
    this._resolvePromise({ value: chunk, done: false });
  }
  _closeSteps(chunk) {
    this._resolvePromise({ value: chunk, done: true });
  }
  _errorSteps(e) {
    this._rejectPromise(e);
  }
};
var SyncByobReadIntoRequest = class {
  constructor() {
    this._promise = void 0;
  }
  _chunkSteps(chunk) {
    this._promise = promiseResolve({ value: chunk, done: false });
  }
  _closeSteps(chunk) {
    this._promise = promiseResolve({ value: chunk, done: true });
  }
  _errorSteps(e) {
    this._promise = promiseRejectedWith(e);
  }
};
function IsReadableStreamBYOBReader(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_readIntoRequests")) {
    return false;
  }
  return x instanceof ReadableStreamBYOBReader;
}
function ReadableStreamBYOBReaderRead(reader, view, min, readIntoRequest) {
  const stream = reader._ownerReadableStream;
  stream._disturbed = true;
  if (stream._state === "errored") {
    readIntoRequest._errorSteps(stream._storedError);
  } else {
    ReadableByteStreamControllerPullInto(
      stream._readableStreamController,
      view,
      min,
      readIntoRequest
    );
  }
}
function ReadableStreamBYOBReaderCanReadSync(reader, view, min) {
  const stream = reader._ownerReadableStream;
  if (stream._state === "errored") {
    return true;
  } else {
    return ReadableByteStreamControllerCanPullIntoSync(
      stream._readableStreamController,
      view,
      min
    );
  }
}
function ReadableStreamBYOBReaderRelease(reader) {
  ReadableStreamReaderGenericRelease(reader);
  const e = readerReleasedException();
  ReadableStreamBYOBReaderErrorReadIntoRequests(reader, e);
}
function ReadableStreamBYOBReaderErrorReadIntoRequests(reader, e) {
  const readIntoRequests = reader._readIntoRequests;
  reader._readIntoRequests = new SimpleQueue();
  readIntoRequests.forEach((readIntoRequest) => {
    readIntoRequest._errorSteps(e);
  });
}
function byobReaderBrandCheckException(name) {
  return new TypeError(`ReadableStreamBYOBReader.prototype.${name} can only be used on a ReadableStreamBYOBReader`);
}

// src/lib/abstract-ops/queuing-strategy.ts
function ExtractHighWaterMark(strategy, defaultHWM) {
  const { highWaterMark } = strategy;
  if (highWaterMark === void 0) {
    return defaultHWM;
  }
  if (number_isnan_default(highWaterMark) || highWaterMark < 0) {
    throw new RangeError("Invalid highWaterMark");
  }
  return highWaterMark;
}
var defaultSizeAlgorithm = () => 1;
function ExtractSizeAlgorithm(strategy) {
  const { size } = strategy;
  if (!size) {
    return defaultSizeAlgorithm;
  }
  return size;
}

// src/lib/validators/queuing-strategy.ts
function convertQueuingStrategy(init, context) {
  assertDictionary(init, context);
  const highWaterMark = init?.highWaterMark;
  const size = init?.size;
  return {
    highWaterMark: highWaterMark === void 0 ? void 0 : convertUnrestrictedDouble(highWaterMark),
    size: size === void 0 ? void 0 : convertQueuingStrategySize(size, `${context} has member 'size' that`)
  };
}
function convertQueuingStrategySize(fn, context) {
  assertFunction(fn, context);
  return (chunk) => convertUnrestrictedDouble(fn(chunk));
}

// src/lib/validators/underlying-sink.ts
function convertUnderlyingSink(original, context) {
  assertDictionary(original, context);
  const abort = original?.abort;
  const close = original?.close;
  const start = original?.start;
  const type = original?.type;
  const write = original?.write;
  return {
    abort: abort === void 0 ? void 0 : convertUnderlyingSinkAbortCallback(abort, original, `${context} has member 'abort' that`),
    close: close === void 0 ? void 0 : convertUnderlyingSinkCloseCallback(close, original, `${context} has member 'close' that`),
    start: start === void 0 ? void 0 : convertUnderlyingSinkStartCallback(start, original, `${context} has member 'start' that`),
    write: write === void 0 ? void 0 : convertUnderlyingSinkWriteCallback(write, original, `${context} has member 'write' that`),
    type
  };
}
function convertUnderlyingSinkAbortCallback(fn, original, context) {
  assertFunction(fn, context);
  return (reason) => promiseCall(fn, original, [reason]);
}
function convertUnderlyingSinkCloseCallback(fn, original, context) {
  assertFunction(fn, context);
  return () => promiseCall(fn, original, []);
}
function convertUnderlyingSinkStartCallback(fn, original, context) {
  assertFunction(fn, context);
  return (controller) => reflectCall(fn, original, [controller]);
}
function convertUnderlyingSinkWriteCallback(fn, original, context) {
  assertFunction(fn, context);
  return (chunk, controller) => promiseCall(fn, original, [chunk, controller]);
}

// src/lib/validators/writable-stream.ts
function assertWritableStream(x, context) {
  if (!IsWritableStream(x)) {
    throw new TypeError(`${context} is not a WritableStream.`);
  }
}

// src/lib/abort-signal.ts
function isAbortSignal(value) {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  try {
    return typeof value.aborted === "boolean";
  } catch {
    return false;
  }
}
function createAbortController() {
  if (typeof AbortController === "function") {
    return new AbortController();
  }
  return void 0;
}

// src/lib/writable-stream.ts
var WritableStream2 = class {
  constructor(rawUnderlyingSink = {}, rawStrategy = {}) {
    if (rawUnderlyingSink === void 0) {
      rawUnderlyingSink = null;
    } else {
      assertObject(rawUnderlyingSink, "First parameter");
    }
    const strategy = convertQueuingStrategy(rawStrategy, "Second parameter");
    const underlyingSink = convertUnderlyingSink(rawUnderlyingSink, "First parameter");
    InitializeWritableStream(this);
    const type = underlyingSink.type;
    if (type !== void 0) {
      throw new RangeError("Invalid type is specified");
    }
    const sizeAlgorithm = ExtractSizeAlgorithm(strategy);
    const highWaterMark = ExtractHighWaterMark(strategy, 1);
    SetUpWritableStreamDefaultControllerFromUnderlyingSink(this, underlyingSink, highWaterMark, sizeAlgorithm);
  }
  /**
   * Returns whether or not the writable stream is locked to a writer.
   */
  get locked() {
    if (!IsWritableStream(this)) {
      throw streamBrandCheckException("locked");
    }
    return IsWritableStreamLocked(this);
  }
  /**
   * Aborts the stream, signaling that the producer can no longer successfully write to the stream and it is to be
   * immediately moved to an errored state, with any queued-up writes discarded. This will also execute any abort
   * mechanism of the underlying sink.
   *
   * The returned promise will fulfill if the stream shuts down successfully, or reject if the underlying sink signaled
   * that there was an error doing so. Additionally, it will reject with a `TypeError` (without attempting to cancel
   * the stream) if the stream is currently locked.
   */
  abort(reason = void 0) {
    if (!IsWritableStream(this)) {
      return promiseRejectedWith(streamBrandCheckException("abort"));
    }
    if (IsWritableStreamLocked(this)) {
      return promiseRejectedWith(new TypeError("Cannot abort a stream that already has a writer"));
    }
    return WritableStreamAbort(this, reason);
  }
  /**
   * Closes the stream. The underlying sink will finish processing any previously-written chunks, before invoking its
   * close behavior. During this time any further attempts to write will fail (without erroring the stream).
   *
   * The method returns a promise that will fulfill if all remaining chunks are successfully written and the stream
   * successfully closes, or rejects if an error is encountered during this process. Additionally, it will reject with
   * a `TypeError` (without attempting to cancel the stream) if the stream is currently locked.
   */
  close() {
    if (!IsWritableStream(this)) {
      return promiseRejectedWith(streamBrandCheckException("close"));
    }
    if (IsWritableStreamLocked(this)) {
      return promiseRejectedWith(new TypeError("Cannot close a stream that already has a writer"));
    }
    if (WritableStreamCloseQueuedOrInFlight(this)) {
      return promiseRejectedWith(new TypeError("Cannot close an already-closing stream"));
    }
    return WritableStreamClose(this);
  }
  /**
   * Creates a {@link WritableStreamDefaultWriter | writer} and locks the stream to the new writer. While the stream
   * is locked, no other writer can be acquired until this one is released.
   *
   * This functionality is especially useful for creating abstractions that desire the ability to write to a stream
   * without interruption or interleaving. By getting a writer for the stream, you can ensure nobody else can write at
   * the same time, which would cause the resulting written data to be unpredictable and probably useless.
   */
  getWriter() {
    if (!IsWritableStream(this)) {
      throw streamBrandCheckException("getWriter");
    }
    return AcquireWritableStreamDefaultWriter(this);
  }
};
Object.defineProperties(WritableStream2.prototype, {
  abort: { enumerable: true },
  close: { enumerable: true },
  getWriter: { enumerable: true },
  locked: { enumerable: true }
});
setFunctionName(WritableStream2.prototype.abort, "abort");
setFunctionName(WritableStream2.prototype.close, "close");
setFunctionName(WritableStream2.prototype.getWriter, "getWriter");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(WritableStream2.prototype, Symbol.toStringTag, {
    value: "WritableStream",
    configurable: true
  });
}
function AcquireWritableStreamDefaultWriter(stream) {
  return new WritableStreamDefaultWriter(stream);
}
function CreateWritableStream(startAlgorithm, writeAlgorithm, closeAlgorithm, abortAlgorithm, highWaterMark = 1, sizeAlgorithm = defaultSizeAlgorithm) {
  const stream = Object.create(WritableStream2.prototype);
  InitializeWritableStream(stream);
  const controller = Object.create(WritableStreamDefaultController.prototype);
  SetUpWritableStreamDefaultController(
    stream,
    controller,
    startAlgorithm,
    writeAlgorithm,
    closeAlgorithm,
    abortAlgorithm,
    highWaterMark,
    sizeAlgorithm
  );
  return stream;
}
function InitializeWritableStream(stream) {
  stream._state = "writable";
  stream._storedError = void 0;
  stream._writer = void 0;
  stream._writableStreamController = void 0;
  stream._writeRequests = new SimpleQueue();
  stream._inFlightWriteRequest = void 0;
  stream._closeRequest = void 0;
  stream._inFlightCloseRequest = void 0;
  stream._pendingAbortRequest = void 0;
  stream._backpressure = false;
}
function IsWritableStream(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_writableStreamController")) {
    return false;
  }
  return x instanceof WritableStream2;
}
function IsWritableStreamLocked(stream) {
  if (stream._writer === void 0) {
    return false;
  }
  return true;
}
function WritableStreamAbort(stream, reason) {
  if (stream._state === "closed" || stream._state === "errored") {
    return promiseResolvedWith(void 0);
  }
  stream._writableStreamController._abortReason = reason;
  stream._writableStreamController._abortController?.abort(reason);
  const state = stream._state;
  if (state === "closed" || state === "errored") {
    return promiseResolvedWith(void 0);
  }
  if (stream._pendingAbortRequest !== void 0) {
    return stream._pendingAbortRequest._promise;
  }
  let wasAlreadyErroring = false;
  if (state === "erroring") {
    wasAlreadyErroring = true;
    reason = void 0;
  }
  const promise = newPromise((resolve, reject) => {
    stream._pendingAbortRequest = {
      _promise: void 0,
      _resolve: resolve,
      _reject: reject,
      _reason: reason,
      _wasAlreadyErroring: wasAlreadyErroring
    };
  });
  stream._pendingAbortRequest._promise = promise;
  if (!wasAlreadyErroring) {
    WritableStreamStartErroring(stream, reason);
  }
  return promise;
}
function WritableStreamClose(stream) {
  const state = stream._state;
  if (state === "closed" || state === "errored") {
    return promiseRejectedWith(new TypeError(`The stream (in ${state} state) is not in the writable state and cannot be closed`));
  }
  const promise = newPromise((resolve, reject) => {
    const closeRequest = {
      _resolve: resolve,
      _reject: reject
    };
    stream._closeRequest = closeRequest;
  });
  const writer = stream._writer;
  if (writer !== void 0 && stream._backpressure && state === "writable") {
    writerReadyPromiseResolve(writer);
  }
  WritableStreamDefaultControllerClose(stream._writableStreamController);
  return promise;
}
function WritableStreamAddWriteRequest(stream, writeRequest) {
  stream._writeRequests.push(writeRequest);
}
function WritableStreamDealWithRejection(stream, error) {
  const state = stream._state;
  if (state === "writable") {
    WritableStreamStartErroring(stream, error);
    return;
  }
  WritableStreamFinishErroring(stream);
}
function WritableStreamStartErroring(stream, reason) {
  const controller = stream._writableStreamController;
  stream._state = "erroring";
  stream._storedError = reason;
  const writer = stream._writer;
  if (writer !== void 0) {
    WritableStreamDefaultWriterEnsureReadyPromiseRejected(writer, reason);
  }
  if (!WritableStreamHasOperationMarkedInFlight(stream) && controller._started) {
    WritableStreamFinishErroring(stream);
  }
}
function WritableStreamFinishErroring(stream) {
  stream._state = "errored";
  stream._writableStreamController[ErrorSteps]();
  const storedError = stream._storedError;
  stream._writeRequests.forEach((writeRequest) => {
    writeRequest._reject(storedError);
  });
  stream._writeRequests = new SimpleQueue();
  if (stream._pendingAbortRequest === void 0) {
    WritableStreamRejectCloseAndClosedPromiseIfNeeded(stream);
    return;
  }
  const abortRequest = stream._pendingAbortRequest;
  stream._pendingAbortRequest = void 0;
  if (abortRequest._wasAlreadyErroring) {
    abortRequest._reject(storedError);
    WritableStreamRejectCloseAndClosedPromiseIfNeeded(stream);
    return;
  }
  const promise = stream._writableStreamController[AbortSteps](abortRequest._reason);
  uponPromise(
    promise,
    () => {
      abortRequest._resolve();
      WritableStreamRejectCloseAndClosedPromiseIfNeeded(stream);
      return null;
    },
    (reason) => {
      abortRequest._reject(reason);
      WritableStreamRejectCloseAndClosedPromiseIfNeeded(stream);
      return null;
    }
  );
}
function WritableStreamFinishInFlightWrite(stream) {
  stream._inFlightWriteRequest._resolve(void 0);
  stream._inFlightWriteRequest = void 0;
}
function WritableStreamFinishInFlightWriteWithError(stream, error) {
  stream._inFlightWriteRequest._reject(error);
  stream._inFlightWriteRequest = void 0;
  WritableStreamDealWithRejection(stream, error);
}
function WritableStreamFinishInFlightClose(stream) {
  stream._inFlightCloseRequest._resolve(void 0);
  stream._inFlightCloseRequest = void 0;
  const state = stream._state;
  if (state === "erroring") {
    stream._storedError = void 0;
    if (stream._pendingAbortRequest !== void 0) {
      stream._pendingAbortRequest._resolve();
      stream._pendingAbortRequest = void 0;
    }
  }
  stream._state = "closed";
  const writer = stream._writer;
  if (writer !== void 0) {
    writerClosedPromiseResolve(writer);
  }
}
function WritableStreamFinishInFlightCloseWithError(stream, error) {
  stream._inFlightCloseRequest._reject(error);
  stream._inFlightCloseRequest = void 0;
  if (stream._pendingAbortRequest !== void 0) {
    stream._pendingAbortRequest._reject(error);
    stream._pendingAbortRequest = void 0;
  }
  WritableStreamDealWithRejection(stream, error);
}
function WritableStreamCloseQueuedOrInFlight(stream) {
  if (stream._closeRequest === void 0 && stream._inFlightCloseRequest === void 0) {
    return false;
  }
  return true;
}
function WritableStreamHasOperationMarkedInFlight(stream) {
  if (stream._inFlightWriteRequest === void 0 && stream._inFlightCloseRequest === void 0) {
    return false;
  }
  return true;
}
function WritableStreamMarkCloseRequestInFlight(stream) {
  stream._inFlightCloseRequest = stream._closeRequest;
  stream._closeRequest = void 0;
}
function WritableStreamMarkFirstWriteRequestInFlight(stream) {
  stream._inFlightWriteRequest = stream._writeRequests.shift();
}
function WritableStreamRejectCloseAndClosedPromiseIfNeeded(stream) {
  if (stream._closeRequest !== void 0) {
    stream._closeRequest._reject(stream._storedError);
    stream._closeRequest = void 0;
  }
  const writer = stream._writer;
  if (writer !== void 0) {
    writerClosedPromiseReject(writer, stream._storedError);
    writerRunStateChangeListener(writer);
  }
}
function WritableStreamUpdateBackpressure(stream, backpressure) {
  const writer = stream._writer;
  if (writer !== void 0 && backpressure !== stream._backpressure) {
    if (backpressure) {
      writerReadyPromiseReset(writer);
    } else {
      writerReadyPromiseResolve(writer);
    }
  }
  stream._backpressure = backpressure;
}
var WritableStreamDefaultWriter = class {
  constructor(stream) {
    assertRequiredArgument(stream, 1, "WritableStreamDefaultWriter");
    assertWritableStream(stream, "First parameter");
    if (IsWritableStreamLocked(stream)) {
      throw new TypeError("This stream has already been locked for exclusive writing by another writer");
    }
    this._ownerWritableStream = stream;
    stream._writer = this;
    writerReadyPromiseReset(this);
    writerClosedPromiseReset(this);
    if (stream._state === "erroring") {
      WritableStreamDefaultWriterEnsureReadyPromiseRejected(this, stream._storedError);
    } else if (stream._state === "errored") {
      writerClosedPromiseSetRejected(this, stream._storedError);
    }
    this._releasedError = void 0;
    this._stateChangeListener = void 0;
  }
  /**
   * Returns a promise that will be fulfilled when the stream becomes closed, or rejected if the stream ever errors or
   * the writer’s lock is released before the stream finishes closing.
   */
  get closed() {
    if (!IsWritableStreamDefaultWriter(this)) {
      return promiseRejectedWith(defaultWriterBrandCheckException("closed"));
    }
    return writerClosedPromise(this);
  }
  /**
   * Returns the desired size to fill the stream’s internal queue. It can be negative, if the queue is over-full.
   * A producer can use this information to determine the right amount of data to write.
   *
   * It will be `null` if the stream cannot be successfully written to (due to either being errored, or having an abort
   * queued up). It will return zero if the stream is closed. And the getter will throw an exception if invoked when
   * the writer’s lock is released.
   */
  get desiredSize() {
    if (!IsWritableStreamDefaultWriter(this)) {
      throw defaultWriterBrandCheckException("desiredSize");
    }
    if (this._ownerWritableStream === void 0) {
      throw writerLockException("desiredSize");
    }
    return WritableStreamDefaultWriterGetDesiredSize(this);
  }
  /**
   * Returns a promise that will be fulfilled when the desired size to fill the stream’s internal queue transitions
   * from non-positive to positive, signaling that it is no longer applying backpressure. Once the desired size dips
   * back to zero or below, the getter will return a new promise that stays pending until the next transition.
   *
   * If the stream becomes errored or aborted, or the writer’s lock is released, the returned promise will become
   * rejected.
   */
  get ready() {
    if (!IsWritableStreamDefaultWriter(this)) {
      return promiseRejectedWith(defaultWriterBrandCheckException("ready"));
    }
    return writerReadyPromise(this);
  }
  /**
   * If the reader is active, behaves the same as {@link WritableStream.abort | stream.abort(reason)}.
   */
  abort(reason = void 0) {
    if (!IsWritableStreamDefaultWriter(this)) {
      return promiseRejectedWith(defaultWriterBrandCheckException("abort"));
    }
    if (this._ownerWritableStream === void 0) {
      return promiseRejectedWith(writerLockException("abort"));
    }
    return WritableStreamDefaultWriterAbort(this, reason);
  }
  /**
   * If the reader is active, behaves the same as {@link WritableStream.close | stream.close()}.
   */
  close() {
    if (!IsWritableStreamDefaultWriter(this)) {
      return promiseRejectedWith(defaultWriterBrandCheckException("close"));
    }
    const stream = this._ownerWritableStream;
    if (stream === void 0) {
      return promiseRejectedWith(writerLockException("close"));
    }
    if (WritableStreamCloseQueuedOrInFlight(stream)) {
      return promiseRejectedWith(new TypeError("Cannot close an already-closing stream"));
    }
    return WritableStreamDefaultWriterClose(this);
  }
  /**
   * Releases the writer’s lock on the corresponding stream. After the lock is released, the writer is no longer active.
   * If the associated stream is errored when the lock is released, the writer will appear errored in the same way from
   * now on; otherwise, the writer will appear closed.
   *
   * Note that the lock can still be released even if some ongoing writes have not yet finished (i.e. even if the
   * promises returned from previous calls to {@link WritableStreamDefaultWriter.write | write()} have not yet settled).
   * It’s not necessary to hold the lock on the writer for the duration of the write; the lock instead simply prevents
   * other producers from writing in an interleaved manner.
   */
  releaseLock() {
    if (!IsWritableStreamDefaultWriter(this)) {
      throw defaultWriterBrandCheckException("releaseLock");
    }
    const stream = this._ownerWritableStream;
    if (stream === void 0) {
      return;
    }
    WritableStreamDefaultWriterRelease(this);
  }
  write(chunk = void 0) {
    if (!IsWritableStreamDefaultWriter(this)) {
      return promiseRejectedWith(defaultWriterBrandCheckException("write"));
    }
    if (this._ownerWritableStream === void 0) {
      return promiseRejectedWith(writerLockException("write to"));
    }
    return WritableStreamDefaultWriterWrite(this, chunk);
  }
};
Object.defineProperties(WritableStreamDefaultWriter.prototype, {
  abort: { enumerable: true },
  close: { enumerable: true },
  releaseLock: { enumerable: true },
  write: { enumerable: true },
  closed: { enumerable: true },
  desiredSize: { enumerable: true },
  ready: { enumerable: true }
});
setFunctionName(WritableStreamDefaultWriter.prototype.abort, "abort");
setFunctionName(WritableStreamDefaultWriter.prototype.close, "close");
setFunctionName(WritableStreamDefaultWriter.prototype.releaseLock, "releaseLock");
setFunctionName(WritableStreamDefaultWriter.prototype.write, "write");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(WritableStreamDefaultWriter.prototype, Symbol.toStringTag, {
    value: "WritableStreamDefaultWriter",
    configurable: true
  });
}
function IsWritableStreamDefaultWriter(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_ownerWritableStream")) {
    return false;
  }
  return x instanceof WritableStreamDefaultWriter;
}
function WritableStreamDefaultWriterAbort(writer, reason) {
  const stream = writer._ownerWritableStream;
  return WritableStreamAbort(stream, reason);
}
function WritableStreamDefaultWriterClose(writer) {
  const stream = writer._ownerWritableStream;
  return WritableStreamClose(stream);
}
function WritableStreamDefaultWriterCloseWithErrorPropagation(writer) {
  const stream = writer._ownerWritableStream;
  const state = stream._state;
  if (WritableStreamCloseQueuedOrInFlight(stream) || state === "closed") {
    return promiseResolvedWith(void 0);
  }
  if (state === "errored") {
    return promiseRejectedWith(stream._storedError);
  }
  return WritableStreamDefaultWriterClose(writer);
}
function WritableStreamDefaultWriterEnsureReadyPromiseRejected(writer, error) {
  if (writer._readyPromise_reject !== void 0) {
    writerReadyPromiseReject(writer, error);
  } else {
    writer._readyPromise = promiseRejectedWith(error);
    setPromiseIsHandledToTrue(writer._readyPromise);
  }
}
function WritableStreamDefaultWriterGetDesiredSize(writer) {
  const stream = writer._ownerWritableStream;
  const state = stream._state;
  if (state === "errored" || state === "erroring") {
    return null;
  }
  if (state === "closed") {
    return 0;
  }
  return WritableStreamDefaultControllerGetDesiredSize(stream._writableStreamController);
}
function WritableStreamDefaultWriterRelease(writer) {
  const stream = writer._ownerWritableStream;
  if (writer._readyPromise_reject !== void 0) {
    writerReadyPromiseReject(writer, writerReleasedError(writer));
  } else {
    writerReadyPromiseReset(writer);
  }
  if (writer._closedPromise_reject !== void 0) {
    writerClosedPromiseReject(writer, writerReleasedError(writer));
  } else {
    writerClosedPromiseReset(writer);
  }
  stream._writer = void 0;
  writer._ownerWritableStream = void 0;
  writer._stateChangeListener = void 0;
}
function WritableStreamDefaultWriterWrite(writer, chunk) {
  let writeRequest;
  const promise = newPromise((resolve, reject) => {
    writeRequest = {
      _resolve: resolve,
      _reject: reject
    };
  });
  WritableStreamDefaultWriterWriteWithRequest(writer, chunk, writeRequest);
  return promise;
}
function WritableStreamDefaultWriterWriteWithRequest(writer, chunk, writeRequest) {
  const stream = writer._ownerWritableStream;
  const controller = stream._writableStreamController;
  const chunkSize = WritableStreamDefaultControllerGetChunkSize(controller, chunk);
  if (stream !== writer._ownerWritableStream) {
    writeRequest._reject(writerLockException("write to"));
    return;
  }
  const state = stream._state;
  if (state === "errored") {
    writeRequest._reject(stream._storedError);
    return;
  }
  if (WritableStreamCloseQueuedOrInFlight(stream) || state === "closed") {
    writeRequest._reject(new TypeError("The stream is closing or closed and cannot be written to"));
    return;
  }
  if (state === "erroring") {
    writeRequest._reject(stream._storedError);
    return;
  }
  WritableStreamAddWriteRequest(stream, writeRequest);
  WritableStreamDefaultControllerWrite(controller, chunk, chunkSize);
}
var closeSentinel = {};
var WritableStreamDefaultController = class {
  constructor() {
    throw new TypeError("Illegal constructor");
  }
  /**
   * The reason which was passed to `WritableStream.abort(reason)` when the stream was aborted.
   *
   * @deprecated
   *  This property has been removed from the specification, see https://github.com/whatwg/streams/pull/1177.
   *  Use {@link WritableStreamDefaultController.signal}'s `reason` instead.
   */
  get abortReason() {
    if (!IsWritableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException("abortReason");
    }
    return this._abortReason;
  }
  /**
   * An `AbortSignal` that can be used to abort the pending write or close operation when the stream is aborted.
   */
  get signal() {
    if (!IsWritableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException("signal");
    }
    if (this._abortController === void 0) {
      throw new TypeError("WritableStreamDefaultController.prototype.signal is not supported");
    }
    return this._abortController.signal;
  }
  /**
   * Closes the controlled writable stream, making all future interactions with it fail with the given error `e`.
   *
   * This method is rarely used, since usually it suffices to return a rejected promise from one of the underlying
   * sink's methods. However, it can be useful for suddenly shutting down a stream in response to an event outside the
   * normal lifecycle of interactions with the underlying sink.
   */
  error(e = void 0) {
    if (!IsWritableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException("error");
    }
    const state = this._controlledWritableStream._state;
    if (state !== "writable") {
      return;
    }
    WritableStreamDefaultControllerError(this, e);
  }
  /** @internal */
  [AbortSteps](reason) {
    const result = this._abortAlgorithm(reason);
    WritableStreamDefaultControllerClearAlgorithms(this);
    return result;
  }
  /** @internal */
  [ErrorSteps]() {
    ResetQueue(this);
  }
};
Object.defineProperties(WritableStreamDefaultController.prototype, {
  abortReason: { enumerable: true },
  signal: { enumerable: true },
  error: { enumerable: true }
});
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(WritableStreamDefaultController.prototype, Symbol.toStringTag, {
    value: "WritableStreamDefaultController",
    configurable: true
  });
}
function IsWritableStreamDefaultController(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_controlledWritableStream")) {
    return false;
  }
  return x instanceof WritableStreamDefaultController;
}
function SetUpWritableStreamDefaultController(stream, controller, startAlgorithm, writeAlgorithm, closeAlgorithm, abortAlgorithm, highWaterMark, sizeAlgorithm) {
  controller._controlledWritableStream = stream;
  stream._writableStreamController = controller;
  controller._queue = void 0;
  controller._queueTotalSize = void 0;
  ResetQueue(controller);
  controller._abortReason = void 0;
  controller._abortController = createAbortController();
  controller._started = false;
  controller._strategySizeAlgorithm = sizeAlgorithm;
  controller._strategyHWM = highWaterMark;
  controller._writeAlgorithm = writeAlgorithm;
  controller._closeAlgorithm = closeAlgorithm;
  controller._abortAlgorithm = abortAlgorithm;
  controller._writeFulfillCallback = void 0;
  controller._writeRejectCallback = void 0;
  const backpressure = WritableStreamDefaultControllerGetBackpressure(controller);
  WritableStreamUpdateBackpressure(stream, backpressure);
  const startResult = startAlgorithm();
  const startFulfillSteps = () => {
    controller._started = true;
    WritableStreamDefaultControllerAdvanceQueueIfNeeded(controller);
    return null;
  };
  if (!typeIsObject(startResult)) {
    _queueMicrotask(startFulfillSteps);
    return;
  }
  uponPromise(
    promiseResolvedWith(startResult),
    startFulfillSteps,
    (r) => {
      controller._started = true;
      WritableStreamDealWithRejection(stream, r);
      return null;
    }
  );
}
function SetUpWritableStreamDefaultControllerFromUnderlyingSink(stream, underlyingSink, highWaterMark, sizeAlgorithm) {
  const controller = Object.create(WritableStreamDefaultController.prototype);
  let startAlgorithm;
  let writeAlgorithm;
  let closeAlgorithm;
  let abortAlgorithm;
  if (underlyingSink.start !== void 0) {
    startAlgorithm = () => underlyingSink.start(controller);
  } else {
    startAlgorithm = () => void 0;
  }
  if (underlyingSink.write !== void 0) {
    writeAlgorithm = (chunk) => underlyingSink.write(chunk, controller);
  } else {
    writeAlgorithm = () => promiseResolvedWith(void 0);
  }
  if (underlyingSink.close !== void 0) {
    closeAlgorithm = () => underlyingSink.close();
  } else {
    closeAlgorithm = () => promiseResolvedWith(void 0);
  }
  if (underlyingSink.abort !== void 0) {
    abortAlgorithm = (reason) => underlyingSink.abort(reason);
  } else {
    abortAlgorithm = () => promiseResolvedWith(void 0);
  }
  SetUpWritableStreamDefaultController(stream, controller, startAlgorithm, writeAlgorithm, closeAlgorithm, abortAlgorithm, highWaterMark, sizeAlgorithm);
}
function WritableStreamDefaultControllerClearAlgorithms(controller) {
  controller._writeAlgorithm = void 0;
  controller._closeAlgorithm = void 0;
  controller._abortAlgorithm = void 0;
  controller._strategySizeAlgorithm = void 0;
  controller._writeFulfillCallback = void 0;
  controller._writeRejectCallback = void 0;
}
function WritableStreamDefaultControllerClose(controller) {
  EnqueueValueWithSize(controller, closeSentinel, 0);
  WritableStreamDefaultControllerAdvanceQueueIfNeeded(controller);
}
function WritableStreamDefaultControllerGetChunkSize(controller, chunk) {
  if (controller._strategySizeAlgorithm === void 0) {
    return 1;
  }
  try {
    return controller._strategySizeAlgorithm(chunk);
  } catch (chunkSizeE) {
    WritableStreamDefaultControllerErrorIfNeeded(controller, chunkSizeE);
    return 1;
  }
}
function WritableStreamDefaultControllerGetDesiredSize(controller) {
  return controller._strategyHWM - controller._queueTotalSize;
}
function WritableStreamDefaultControllerWrite(controller, chunk, chunkSize) {
  try {
    EnqueueValueWithSize(controller, chunk, chunkSize);
  } catch (enqueueE) {
    WritableStreamDefaultControllerErrorIfNeeded(controller, enqueueE);
    return;
  }
  const stream = controller._controlledWritableStream;
  if (!WritableStreamCloseQueuedOrInFlight(stream) && stream._state === "writable") {
    const backpressure = WritableStreamDefaultControllerGetBackpressure(controller);
    WritableStreamUpdateBackpressure(stream, backpressure);
  }
  WritableStreamDefaultControllerAdvanceQueueIfNeeded(controller);
}
function WritableStreamDefaultControllerAdvanceQueueIfNeeded(controller) {
  const stream = controller._controlledWritableStream;
  if (!controller._started) {
    return;
  }
  if (stream._inFlightWriteRequest !== void 0) {
    return;
  }
  const state = stream._state;
  if (state === "erroring") {
    WritableStreamFinishErroring(stream);
    return;
  }
  if (controller._queue.length === 0) {
    return;
  }
  const value = PeekQueueValue(controller);
  if (value === closeSentinel) {
    WritableStreamDefaultControllerProcessClose(controller);
  } else {
    WritableStreamDefaultControllerProcessWrite(controller, value);
  }
}
function WritableStreamDefaultControllerErrorIfNeeded(controller, error) {
  if (controller._controlledWritableStream._state === "writable") {
    WritableStreamDefaultControllerError(controller, error);
  }
}
function WritableStreamDefaultControllerProcessClose(controller) {
  const stream = controller._controlledWritableStream;
  WritableStreamMarkCloseRequestInFlight(stream);
  DequeueValue(controller);
  const sinkClosePromise = controller._closeAlgorithm();
  WritableStreamDefaultControllerClearAlgorithms(controller);
  uponPromise(
    sinkClosePromise,
    () => {
      WritableStreamFinishInFlightClose(stream);
      return null;
    },
    (reason) => {
      WritableStreamFinishInFlightCloseWithError(stream, reason);
      return null;
    }
  );
}
function WritableStreamDefaultControllerProcessWrite(controller, chunk) {
  const stream = controller._controlledWritableStream;
  WritableStreamMarkFirstWriteRequestInFlight(stream);
  let writeFulfillCallback = controller._writeFulfillCallback;
  let writeRejectCallback = controller._writeRejectCallback;
  if (writeFulfillCallback === void 0) {
    writeFulfillCallback = () => {
      WritableStreamFinishInFlightWrite(stream);
      const state = stream._state;
      DequeueValue(controller);
      if (!WritableStreamCloseQueuedOrInFlight(stream) && state === "writable") {
        const backpressure = WritableStreamDefaultControllerGetBackpressure(controller);
        WritableStreamUpdateBackpressure(stream, backpressure);
      }
      WritableStreamDefaultControllerAdvanceQueueIfNeeded(controller);
      return null;
    };
    writeRejectCallback = (reason) => {
      if (stream._state === "writable") {
        WritableStreamDefaultControllerClearAlgorithms(controller);
      }
      WritableStreamFinishInFlightWriteWithError(stream, reason);
      return null;
    };
    controller._writeFulfillCallback = writeFulfillCallback;
    controller._writeRejectCallback = writeRejectCallback;
  }
  const sinkWritePromise = controller._writeAlgorithm(chunk);
  uponPromise(
    sinkWritePromise,
    writeFulfillCallback,
    writeRejectCallback
  );
}
function WritableStreamDefaultControllerGetBackpressure(controller) {
  const desiredSize = WritableStreamDefaultControllerGetDesiredSize(controller);
  return desiredSize <= 0;
}
function WritableStreamDefaultControllerError(controller, error) {
  const stream = controller._controlledWritableStream;
  WritableStreamDefaultControllerClearAlgorithms(controller);
  WritableStreamStartErroring(stream, error);
}
function streamBrandCheckException(name) {
  return new TypeError(`WritableStream.prototype.${name} can only be used on a WritableStream`);
}
function defaultControllerBrandCheckException(name) {
  return new TypeError(`WritableStreamDefaultController.prototype.${name} can only be used on a WritableStreamDefaultController`);
}
function defaultWriterBrandCheckException(name) {
  return new TypeError(`WritableStreamDefaultWriter.prototype.${name} can only be used on a WritableStreamDefaultWriter`);
}
function writerLockException(name) {
  return new TypeError(`Cannot ${name} a stream using a released writer`);
}
function writerReleasedException() {
  return new TypeError(`Writer was released`);
}
function writerSetStateChangeListener(writer, listener) {
  writer._stateChangeListener = listener;
}
function writerRunStateChangeListener(writer) {
  const listener = writer._stateChangeListener;
  if (listener !== void 0) {
    writer._stateChangeListener = void 0;
    listener();
  }
}
function writerReleasedError(writer) {
  if (writer._releasedError === void 0) {
    writer._releasedError = writerReleasedException();
  }
  return writer._releasedError;
}
function writerClosedPromise(writer) {
  if (writer._closedPromise === void 0) {
    const stream = writer._ownerWritableStream;
    if (stream === void 0) {
      writer._closedPromise = promiseRejectedWith(writerReleasedError(writer));
      setPromiseIsHandledToTrue(writer._closedPromise);
    } else {
      switch (stream._state) {
        case "writable":
        case "erroring":
        case "errored":
          writer._closedPromise = newPromise((resolve, reject) => {
            writer._closedPromise_resolve = resolve;
            writer._closedPromise_reject = reject;
          });
          break;
        case "closed":
          writer._closedPromise = promiseResolve(void 0);
          break;
      }
    }
  }
  return writer._closedPromise;
}
function writerClosedPromiseSetRejected(writer, reason) {
  writer._closedPromise = promiseRejectedWith(reason);
  setPromiseIsHandledToTrue(writer._closedPromise);
  writer._closedPromise_resolve = void 0;
  writer._closedPromise_reject = void 0;
}
function writerClosedPromiseReject(writer, reason) {
  if (writer._closedPromise === void 0) {
    writerClosedPromiseSetRejected(writer, reason);
    return;
  }
  if (writer._closedPromise_reject === void 0) {
    return;
  }
  setPromiseIsHandledToTrue(writer._closedPromise);
  writer._closedPromise_reject(reason);
  writer._closedPromise_resolve = void 0;
  writer._closedPromise_reject = void 0;
}
function writerClosedPromiseReset(writer) {
  writer._closedPromise = void 0;
  writer._closedPromise_resolve = void 0;
  writer._closedPromise_reject = void 0;
}
function writerClosedPromiseResolve(writer) {
  if (writer._closedPromise_resolve === void 0) {
    return;
  }
  writer._closedPromise_resolve(void 0);
  writer._closedPromise_resolve = void 0;
  writer._closedPromise_reject = void 0;
}
function writerReadyPromise(writer) {
  if (writer._readyPromise === void 0) {
    const stream = writer._ownerWritableStream;
    if (stream === void 0) {
      writer._readyPromise = promiseRejectedWith(writerReleasedError(writer));
      setPromiseIsHandledToTrue(writer._readyPromise);
    } else {
      switch (stream._state) {
        case "writable":
          if (!WritableStreamCloseQueuedOrInFlight(stream) && stream._backpressure) {
            writer._readyPromise = newPromise((resolve, reject) => {
              writer._readyPromise_resolve = resolve;
              writer._readyPromise_reject = reject;
            });
          } else {
            writer._readyPromise = promiseResolve(void 0);
          }
          break;
        case "closed":
          writer._readyPromise = promiseResolve(void 0);
          break;
        case "erroring":
        case "errored":
          writer._readyPromise = promiseRejectedWith(stream._storedError);
          setPromiseIsHandledToTrue(writer._readyPromise);
          break;
      }
    }
  }
  return writer._readyPromise;
}
function writerReadyPromiseReject(writer, reason) {
  if (writer._readyPromise_reject === void 0) {
    return;
  }
  setPromiseIsHandledToTrue(writer._readyPromise);
  writer._readyPromise_reject(reason);
  writer._readyPromise_resolve = void 0;
  writer._readyPromise_reject = void 0;
}
function writerReadyPromiseReset(writer) {
  writer._readyPromise = void 0;
  writer._readyPromise_resolve = void 0;
  writer._readyPromise_reject = void 0;
}
function writerReadyPromiseResolve(writer) {
  if (writer._readyPromise_resolve === void 0) {
    return;
  }
  writer._readyPromise_resolve(void 0);
  writer._readyPromise_resolve = void 0;
  writer._readyPromise_reject = void 0;
}

// src/globals.ts
function getGlobals() {
  if (typeof globalThis !== "undefined") {
    return globalThis;
  } else if (typeof self !== "undefined") {
    return self;
  } else if (typeof global !== "undefined") {
    return global;
  }
  return void 0;
}
var globals = getGlobals();

// src/stub/dom-exception.ts
function isDOMExceptionConstructor(ctor) {
  if (!(typeof ctor === "function" || typeof ctor === "object")) {
    return false;
  }
  if (ctor.name !== "DOMException") {
    return false;
  }
  try {
    new ctor();
    return true;
  } catch {
    return false;
  }
}
function getFromGlobal() {
  const ctor = globals?.DOMException;
  return isDOMExceptionConstructor(ctor) ? ctor : void 0;
}
function createPolyfill() {
  const ctor = function DOMException2(message, name) {
    this.message = message || "";
    this.name = name || "Error";
    if (Error.captureStackTrace) {
      Error.captureStackTrace(this, this.constructor);
    }
  };
  setFunctionName(ctor, "DOMException");
  ctor.prototype = Object.create(Error.prototype);
  Object.defineProperty(ctor.prototype, "constructor", { value: ctor, writable: true, configurable: true });
  return ctor;
}
var DOMException = getFromGlobal() || createPolyfill();

// src/lib/readable-stream/pipe.ts
function ReadableStreamPipeTo(source, dest, preventClose, preventAbort, preventCancel, signal) {
  const reader = AcquireReadableStreamDefaultReader(source);
  const writer = AcquireWritableStreamDefaultWriter(dest);
  source._disturbed = true;
  return newPromise((resolve, reject) => {
    const engine = new PipeEngine(
      source,
      dest,
      reader,
      writer,
      preventClose,
      preventAbort,
      preventCancel,
      signal,
      resolve,
      reject
    );
    engine._start();
  });
}
var resolvedPromise = promiseResolvedWith(void 0);
var resolvedTruePromise = promiseResolvedWith(true);
var returnFalse = () => false;
var PipeEngine = class {
  constructor(source, dest, reader, writer, preventClose, preventAbort, preventCancel, signal, resolve, reject) {
    this._abortAlgorithm = void 0;
    this._shuttingDown = false;
    // The action to perform while shutting down, and the error to shut down with (if any).
    this._shutdownAction = void 0;
    this._shutdownIsError = false;
    this._shutdownError = void 0;
    // The pending read of the current pipe step, if any.
    this._resolveStep = void 0;
    this._rejectStep = void 0;
    // The first state change of the source or the destination.
    this._stateChange = 0 /* None */;
    this._stateChangeError = void 0;
    this._resolveStateChange = void 0;
    // This is used to keep track of the spec's requirement that we wait for ongoing writes during shutdown.
    // In the specification, currentWrite is the last write's promise transformed with a no-op rejection handler,
    // so it fulfills one microtask after the last write settles.
    // Optimization: instead of creating these promises for every write, we track writes with lightweight
    // write requests, and only materialize currentWrite when the pipe starts shutting down.
    this._currentWrite = void 0;
    // The number of the last write, and whether it has settled.
    this._lastWrite = 0;
    this._lastWriteSettled = true;
    // The number of pending microtasks that stand in for the reactions that would settle currentWrite.
    this._pendingSettleTicks = 0;
    // Resolves the materialized currentWrite (or the promise it is derived from).
    this._resolveCurrentWrite = void 0;
    this._source = source;
    this._dest = dest;
    this._reader = reader;
    this._writer = writer;
    this._preventClose = preventClose;
    this._preventAbort = preventAbort;
    this._preventCancel = preventCancel;
    this._signal = signal;
    this._resolve = resolve;
    this._reject = reject;
    this._next = (done) => {
      if (done) {
        this._resolveLoop();
      } else {
        PerformPromiseThen(this._pipeStep(), this._next, this._rejectLoop);
      }
    };
    this._stepExecutor = (resolveStep, rejectStep) => {
      this._resolveStep = resolveStep;
      this._rejectStep = rejectStep;
    };
    this._settleTick = () => {
      this._pendingSettleTicks--;
      if (this._pendingSettleTicks === 0 && this._lastWriteSettled) {
        this._runResolveCurrentWrite();
      }
      return null;
    };
  }
  _start() {
    const source = this._source;
    const dest = this._dest;
    const signal = this._signal;
    if (signal !== void 0) {
      const abortAlgorithm = this._abortAlgorithm = () => this._abort();
      if (signal.aborted) {
        abortAlgorithm();
        return;
      }
      signal.addEventListener("abort", abortAlgorithm);
    }
    if (source._state === "errored") {
      this._sourceErrored(source._storedError);
    }
    if (dest._state === "errored") {
      this._destErrored(dest._storedError);
    }
    if (source._state === "closed") {
      this._sourceClosed();
    }
    if (WritableStreamCloseQueuedOrInFlight(dest) || dest._state === "closed") {
      const destClosed = new TypeError("the destination writable stream closed before all data could be piped to it");
      if (!this._preventCancel) {
        this._shutdownWithAction(this._cancelSource, true, destClosed);
      } else {
        this._shutdown(true, destClosed);
      }
    }
    if (!this._shuttingDown) {
      this._watchForStateChanges();
      setPromiseIsHandledToTrue(this._pipeLoop());
    }
  }
  _abort() {
    const signal = this._signal;
    const error = signal.reason !== void 0 ? signal.reason : new DOMException("Aborted", "AbortError");
    this._shutdownWithAction(this._abortDestAndCancelSource, true, error);
  }
  // Using reader and writer, read all chunks from this and write them to dest
  // - Backpressure must be enforced
  // - Shutdown must stop all activity
  _pipeLoop() {
    return newPromise((resolveLoop, rejectLoop) => {
      this._resolveLoop = resolveLoop;
      this._rejectLoop = rejectLoop;
      this._next(false);
    });
  }
  _pipeStep() {
    const source = this._source;
    const dest = this._dest;
    const reader = this._reader;
    while (!this._shuttingDown && !dest._backpressure && dest._state === "writable" && !WritableStreamCloseQueuedOrInFlight(dest) && source._state === "readable" && ReadableStreamDefaultReaderCanReadSync(reader)) {
      ReadableStreamDefaultReaderRead(reader, this);
    }
    if (this._shuttingDown) {
      return resolvedTruePromise;
    }
    if (dest._backpressure) {
      return PerformPromiseThen(writerReadyPromise(this._writer), returnFalse);
    }
    const stepPromise = newPromise(this._stepExecutor);
    ReadableStreamDefaultReaderRead(reader, this);
    return stepPromise;
  }
  // The engine is the read request for every read of the pipe.
  // A synchronous read (in the fast path of a pipe step) always has a chunk available,
  // otherwise the pending read of the current pipe step is settled.
  _chunkSteps(chunk) {
    this._write(chunk);
    const resolveStep = this._resolveStep;
    if (resolveStep !== void 0) {
      this._resolveStep = void 0;
      this._rejectStep = void 0;
      resolveStep(false);
    }
  }
  _closeSteps() {
    const resolveStep = this._resolveStep;
    this._resolveStep = void 0;
    this._rejectStep = void 0;
    resolveStep(true);
  }
  _errorSteps(e) {
    const rejectStep = this._rejectStep;
    this._resolveStep = void 0;
    this._rejectStep = void 0;
    rejectStep(e);
  }
  // Instead of reacting to the closed promises of the reader and the writer (which would need to be materialized
  // and then rejected again on release), listen for state changes directly. The first change settles a single
  // promise that the pipe reacts to, so the shutdown steps still run in the same microtask as a reaction on
  // the closed promise would have, and in the async context of the pipeTo() call.
  _watchForStateChanges() {
    const source = this._source;
    const dest = this._dest;
    const stateChangePromise = newPromise((resolveFn) => {
      this._resolveStateChange = resolveFn;
    });
    uponFulfillment(stateChangePromise, () => {
      this._runStateChangeSteps();
      return null;
    });
    if (source._state === "readable") {
      readerSetStateChangeListener(this._reader, () => {
        if (source._state === "errored") {
          this._onStateChange(1 /* SourceErrored */, source._storedError);
        } else {
          this._onStateChange(2 /* SourceClosed */, void 0);
        }
      });
    }
    if (dest._state === "writable" || dest._state === "erroring") {
      writerSetStateChangeListener(this._writer, () => {
        this._onStateChange(3 /* DestErrored */, dest._storedError);
      });
    }
  }
  _onStateChange(stateChange, storedError) {
    if (this._stateChange !== 0 /* None */) {
      return;
    }
    this._stateChange = stateChange;
    this._stateChangeError = storedError;
    this._resolveStateChange();
  }
  _runStateChangeSteps() {
    switch (this._stateChange) {
      case 1 /* SourceErrored */:
        this._sourceErrored(this._stateChangeError);
        break;
      case 2 /* SourceClosed */:
        this._sourceClosed();
        break;
      case 3 /* DestErrored */:
        this._destErrored(this._stateChangeError);
        break;
      default:
        unexpected();
    }
  }
  // Errors must be propagated forward
  _sourceErrored(storedError) {
    if (!this._preventAbort) {
      this._shutdownWithAction(this._abortDest, true, storedError);
    } else {
      this._shutdown(true, storedError);
    }
  }
  // Errors must be propagated backward
  _destErrored(storedError) {
    if (!this._preventCancel) {
      this._shutdownWithAction(this._cancelSource, true, storedError);
    } else {
      this._shutdown(true, storedError);
    }
  }
  // Closing must be propagated forward
  _sourceClosed() {
    if (!this._preventClose) {
      this._shutdownWithAction(this._closeDest, false, void 0);
    } else {
      this._shutdown(false, void 0);
    }
  }
  // Shutdown actions. The error (if any) is the shutdown error.
  _abortDest() {
    return WritableStreamAbort(this._dest, this._shutdownError);
  }
  _cancelSource() {
    return ReadableStreamCancel(this._source, this._shutdownError);
  }
  _closeDest() {
    return WritableStreamDefaultWriterCloseWithErrorPropagation(this._writer);
  }
  _abortDestAndCancelSource() {
    const source = this._source;
    const dest = this._dest;
    const error = this._shutdownError;
    const promises = [];
    if (!this._preventAbort) {
      promises.push(dest._state === "writable" ? WritableStreamAbort(dest, error) : promiseResolvedWith(void 0));
    }
    if (!this._preventCancel) {
      promises.push(source._state === "readable" ? ReadableStreamCancel(source, error) : promiseResolvedWith(void 0));
    }
    return Promise.all(promises);
  }
  _shutdownWithAction(action, originalIsError, originalError) {
    if (this._shuttingDown) {
      return;
    }
    this._shuttingDown = true;
    this._shutdownAction = action;
    this._shutdownIsError = originalIsError;
    this._shutdownError = originalError;
    const dest = this._dest;
    if (dest._state === "writable" && !WritableStreamCloseQueuedOrInFlight(dest)) {
      uponFulfillment(this._waitForWritesToFinish(), () => this._performShutdownAction());
    } else {
      this._performShutdownAction();
    }
  }
  _performShutdownAction() {
    uponPromise(
      this._shutdownAction.call(this),
      () => this._finalize(this._shutdownIsError, this._shutdownError),
      (newError) => this._finalize(true, newError)
    );
    return null;
  }
  _shutdown(isError, error) {
    if (this._shuttingDown) {
      return;
    }
    this._shuttingDown = true;
    const dest = this._dest;
    if (dest._state === "writable" && !WritableStreamCloseQueuedOrInFlight(dest)) {
      uponFulfillment(this._waitForWritesToFinish(), () => this._finalize(isError, error));
    } else {
      this._finalize(isError, error);
    }
  }
  _finalize(isError, error) {
    WritableStreamDefaultWriterRelease(this._writer);
    ReadableStreamReaderGenericRelease(this._reader);
    if (this._signal !== void 0) {
      this._signal.removeEventListener("abort", this._abortAlgorithm);
    }
    if (isError) {
      this._reject(error);
    } else {
      this._resolve(void 0);
    }
    return null;
  }
  _write(chunk) {
    if (this._currentWrite !== void 0) {
      this._currentWrite = PerformPromiseThen(
        WritableStreamDefaultWriterWrite(this._writer, chunk),
        void 0,
        noop
      );
      return;
    }
    const writeNumber = ++this._lastWrite;
    this._lastWriteSettled = false;
    WritableStreamDefaultWriterWriteWithRequest(this._writer, chunk, new PipeWriteRequest(this, writeNumber));
  }
  _writeSettled(writeNumber) {
    if (writeNumber !== this._lastWrite) {
      return;
    }
    this._lastWriteSettled = true;
    if (this._currentWrite !== void 0) {
      this._runResolveCurrentWrite();
      return;
    }
    this._pendingSettleTicks++;
    PerformPromiseThen(resolvedPromise, this._settleTick);
  }
  _runResolveCurrentWrite() {
    const resolveCurrentWrite = this._resolveCurrentWrite;
    if (resolveCurrentWrite !== void 0) {
      this._resolveCurrentWrite = void 0;
      resolveCurrentWrite();
    }
  }
  _waitForWritesToFinish() {
    if (this._currentWrite === void 0) {
      if (!this._lastWriteSettled) {
        this._currentWrite = PerformPromiseThen(
          newPromise((resolveFn) => {
            this._resolveCurrentWrite = resolveFn;
          }),
          void 0,
          noop
        );
      } else if (this._pendingSettleTicks > 0) {
        this._currentWrite = newPromise((resolveFn) => {
          this._resolveCurrentWrite = resolveFn;
        });
      } else {
        this._currentWrite = resolvedPromise;
      }
    }
    const oldCurrentWrite = this._currentWrite;
    return PerformPromiseThen(
      oldCurrentWrite,
      () => oldCurrentWrite !== this._currentWrite ? this._waitForWritesToFinish() : void 0
    );
  }
};
var PipeWriteRequest = class {
  constructor(_engine, _writeNumber) {
    this._engine = _engine;
    this._writeNumber = _writeNumber;
  }
  _resolve() {
    this._engine._writeSettled(this._writeNumber);
  }
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  _reject(_reason) {
    this._engine._writeSettled(this._writeNumber);
  }
};

// src/lib/readable-stream/default-controller.ts
var ReadableStreamDefaultController = class {
  constructor() {
    throw new TypeError("Illegal constructor");
  }
  /**
   * Returns the desired size to fill the controlled stream's internal queue. It can be negative, if the queue is
   * over-full. An underlying source ought to use this information to determine when and how to apply backpressure.
   */
  get desiredSize() {
    if (!IsReadableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException2("desiredSize");
    }
    return ReadableStreamDefaultControllerGetDesiredSize(this);
  }
  /**
   * Closes the controlled readable stream. Consumers will still be able to read any previously-enqueued chunks from
   * the stream, but once those are read, the stream will become closed.
   */
  close() {
    if (!IsReadableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException2("close");
    }
    if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(this)) {
      throw new TypeError("The stream is not in a state that permits close");
    }
    ReadableStreamDefaultControllerClose(this);
  }
  enqueue(chunk = void 0) {
    if (!IsReadableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException2("enqueue");
    }
    if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(this)) {
      throw new TypeError("The stream is not in a state that permits enqueue");
    }
    return ReadableStreamDefaultControllerEnqueue(this, chunk);
  }
  /**
   * Errors the controlled readable stream, making all future interactions with it fail with the given error `e`.
   */
  error(e = void 0) {
    if (!IsReadableStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException2("error");
    }
    ReadableStreamDefaultControllerError(this, e);
  }
  /** @internal */
  [CancelSteps](reason) {
    ResetQueue(this);
    const result = this._cancelAlgorithm(reason);
    ReadableStreamDefaultControllerClearAlgorithms(this);
    return result;
  }
  /** @internal */
  [PullSteps](readRequest) {
    const stream = this._controlledReadableStream;
    if (this._queue.length > 0) {
      const chunk = DequeueValue(this);
      if (this._closeRequested && this._queue.length === 0) {
        ReadableStreamDefaultControllerClearAlgorithms(this);
        ReadableStreamClose(stream);
      } else {
        ReadableStreamDefaultControllerCallPullIfNeeded(this);
      }
      readRequest._chunkSteps(chunk);
    } else {
      ReadableStreamAddReadRequest(stream, readRequest);
      ReadableStreamDefaultControllerCallPullIfNeeded(this);
    }
  }
  /** @internal */
  [CanPullSyncSteps]() {
    return this._queue.length > 0;
  }
  /** @internal */
  [ReleaseSteps]() {
  }
};
Object.defineProperties(ReadableStreamDefaultController.prototype, {
  close: { enumerable: true },
  enqueue: { enumerable: true },
  error: { enumerable: true },
  desiredSize: { enumerable: true }
});
setFunctionName(ReadableStreamDefaultController.prototype.close, "close");
setFunctionName(ReadableStreamDefaultController.prototype.enqueue, "enqueue");
setFunctionName(ReadableStreamDefaultController.prototype.error, "error");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableStreamDefaultController.prototype, Symbol.toStringTag, {
    value: "ReadableStreamDefaultController",
    configurable: true
  });
}
function IsReadableStreamDefaultController(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_controlledReadableStream")) {
    return false;
  }
  return x instanceof ReadableStreamDefaultController;
}
var noPullAlgorithm = () => promiseResolvedWith(void 0);
function ReadableStreamDefaultControllerCallPullIfNeeded(controller) {
  const shouldPull = ReadableStreamDefaultControllerShouldCallPull(controller);
  if (!shouldPull) {
    return;
  }
  if (controller._pullAlgorithm === noPullAlgorithm) {
    return;
  }
  if (controller._pulling) {
    controller._pullAgain = true;
    return;
  }
  controller._pulling = true;
  let pullFulfillCallback = controller._pullFulfillCallback;
  let pullRejectCallback = controller._pullRejectCallback;
  if (pullFulfillCallback === void 0) {
    pullFulfillCallback = () => {
      controller._pulling = false;
      if (controller._pullAgain) {
        controller._pullAgain = false;
        ReadableStreamDefaultControllerCallPullIfNeeded(controller);
      }
      return null;
    };
    pullRejectCallback = (e) => {
      ReadableStreamDefaultControllerError(controller, e);
      return null;
    };
    controller._pullFulfillCallback = pullFulfillCallback;
    controller._pullRejectCallback = pullRejectCallback;
  }
  const pullPromise = controller._pullAlgorithm();
  uponPromise(
    pullPromise,
    pullFulfillCallback,
    pullRejectCallback
  );
}
function ReadableStreamDefaultControllerShouldCallPull(controller) {
  const stream = controller._controlledReadableStream;
  if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(controller)) {
    return false;
  }
  if (!controller._started) {
    return false;
  }
  if (IsReadableStreamLocked(stream) && ReadableStreamGetNumReadRequests(stream) > 0) {
    return true;
  }
  const desiredSize = ReadableStreamDefaultControllerGetDesiredSize(controller);
  if (desiredSize > 0) {
    return true;
  }
  return false;
}
function ReadableStreamDefaultControllerClearAlgorithms(controller) {
  controller._pullAlgorithm = void 0;
  controller._cancelAlgorithm = void 0;
  controller._strategySizeAlgorithm = void 0;
  controller._pullFulfillCallback = void 0;
  controller._pullRejectCallback = void 0;
}
function ReadableStreamDefaultControllerClose(controller) {
  if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(controller)) {
    return;
  }
  const stream = controller._controlledReadableStream;
  controller._closeRequested = true;
  if (controller._queue.length === 0) {
    ReadableStreamDefaultControllerClearAlgorithms(controller);
    ReadableStreamClose(stream);
  }
}
function ReadableStreamDefaultControllerEnqueue(controller, chunk) {
  if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(controller)) {
    return;
  }
  const stream = controller._controlledReadableStream;
  if (IsReadableStreamLocked(stream) && ReadableStreamGetNumReadRequests(stream) > 0) {
    ReadableStreamFulfillReadRequest(stream, chunk, false);
  } else {
    let chunkSize;
    try {
      chunkSize = controller._strategySizeAlgorithm(chunk);
    } catch (chunkSizeE) {
      ReadableStreamDefaultControllerError(controller, chunkSizeE);
      throw chunkSizeE;
    }
    try {
      EnqueueValueWithSize(controller, chunk, chunkSize);
    } catch (enqueueE) {
      ReadableStreamDefaultControllerError(controller, enqueueE);
      throw enqueueE;
    }
  }
  ReadableStreamDefaultControllerCallPullIfNeeded(controller);
}
function ReadableStreamDefaultControllerError(controller, e) {
  const stream = controller._controlledReadableStream;
  if (stream._state !== "readable") {
    return;
  }
  ResetQueue(controller);
  ReadableStreamDefaultControllerClearAlgorithms(controller);
  ReadableStreamError(stream, e);
}
function ReadableStreamDefaultControllerGetDesiredSize(controller) {
  const state = controller._controlledReadableStream._state;
  if (state === "errored") {
    return null;
  }
  if (state === "closed") {
    return 0;
  }
  return controller._strategyHWM - controller._queueTotalSize;
}
function ReadableStreamDefaultControllerHasBackpressure(controller) {
  if (ReadableStreamDefaultControllerShouldCallPull(controller)) {
    return false;
  }
  return true;
}
function ReadableStreamDefaultControllerCanCloseOrEnqueue(controller) {
  const state = controller._controlledReadableStream._state;
  if (!controller._closeRequested && state === "readable") {
    return true;
  }
  return false;
}
function SetUpReadableStreamDefaultController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark, sizeAlgorithm) {
  controller._controlledReadableStream = stream;
  controller._queue = void 0;
  controller._queueTotalSize = void 0;
  ResetQueue(controller);
  controller._started = false;
  controller._closeRequested = false;
  controller._pullAgain = false;
  controller._pulling = false;
  controller._pullFulfillCallback = void 0;
  controller._pullRejectCallback = void 0;
  controller._strategySizeAlgorithm = sizeAlgorithm;
  controller._strategyHWM = highWaterMark;
  controller._pullAlgorithm = pullAlgorithm;
  controller._cancelAlgorithm = cancelAlgorithm;
  stream._readableStreamController = controller;
  const startResult = startAlgorithm();
  const startFulfillSteps = () => {
    controller._started = true;
    ReadableStreamDefaultControllerCallPullIfNeeded(controller);
    return null;
  };
  if (startResult === void 0 && pullAlgorithm === noPullAlgorithm) {
    controller._started = true;
    return;
  }
  if (!typeIsObject(startResult)) {
    _queueMicrotask(startFulfillSteps);
    return;
  }
  uponPromise(
    promiseResolvedWith(startResult),
    startFulfillSteps,
    (r) => {
      ReadableStreamDefaultControllerError(controller, r);
      return null;
    }
  );
}
function SetUpReadableStreamDefaultControllerFromUnderlyingSource(stream, underlyingSource, highWaterMark, sizeAlgorithm) {
  const controller = Object.create(ReadableStreamDefaultController.prototype);
  let startAlgorithm;
  let pullAlgorithm;
  let cancelAlgorithm;
  if (underlyingSource.start !== void 0) {
    startAlgorithm = () => underlyingSource.start(controller);
  } else {
    startAlgorithm = () => void 0;
  }
  if (underlyingSource.pull !== void 0) {
    pullAlgorithm = () => underlyingSource.pull(controller);
  } else {
    pullAlgorithm = noPullAlgorithm;
  }
  if (underlyingSource.cancel !== void 0) {
    cancelAlgorithm = (reason) => underlyingSource.cancel(reason);
  } else {
    cancelAlgorithm = () => promiseResolvedWith(void 0);
  }
  SetUpReadableStreamDefaultController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark, sizeAlgorithm);
}
function defaultControllerBrandCheckException2(name) {
  return new TypeError(`ReadableStreamDefaultController.prototype.${name} can only be used on a ReadableStreamDefaultController`);
}

// src/lib/readable-stream/tee.ts
function ReadableStreamTee(stream, cloneForBranch2) {
  if (IsReadableByteStreamController(stream._readableStreamController)) {
    return ReadableByteStreamTee(stream);
  }
  return ReadableStreamDefaultTee(stream, cloneForBranch2);
}
function ReadableStreamDefaultTee(stream, cloneForBranch2) {
  const reader = AcquireReadableStreamDefaultReader(stream);
  let reading = false;
  let readAgain = false;
  let canceled1 = false;
  let canceled2 = false;
  let reason1;
  let reason2;
  let branch1;
  let branch2;
  let resolveCancelPromise;
  const cancelPromise = newPromise((resolve) => {
    resolveCancelPromise = resolve;
  });
  let pendingChunk;
  const chunkMicrotask = () => {
    readAgain = false;
    const chunk1 = pendingChunk;
    const chunk2 = pendingChunk;
    pendingChunk = void 0;
    if (!canceled1) {
      ReadableStreamDefaultControllerEnqueue(branch1._readableStreamController, chunk1);
    }
    if (!canceled2) {
      ReadableStreamDefaultControllerEnqueue(branch2._readableStreamController, chunk2);
    }
    reading = false;
    if (readAgain) {
      pullAlgorithm();
    }
  };
  const readRequest = {
    _chunkSteps: (chunk) => {
      pendingChunk = chunk;
      _queueMicrotask(chunkMicrotask);
    },
    _closeSteps: () => {
      reading = false;
      if (!canceled1) {
        ReadableStreamDefaultControllerClose(branch1._readableStreamController);
      }
      if (!canceled2) {
        ReadableStreamDefaultControllerClose(branch2._readableStreamController);
      }
      if (!canceled1 || !canceled2) {
        resolveCancelPromise(void 0);
      }
    },
    _errorSteps: () => {
      reading = false;
    }
  };
  function pullAlgorithm() {
    if (reading) {
      readAgain = true;
      return promiseResolvedWith(void 0);
    }
    reading = true;
    ReadableStreamDefaultReaderRead(reader, readRequest);
    return promiseResolvedWith(void 0);
  }
  function cancel1Algorithm(reason) {
    canceled1 = true;
    reason1 = reason;
    if (canceled2) {
      const compositeReason = CreateArrayFromList([reason1, reason2]);
      const cancelResult = ReadableStreamCancel(stream, compositeReason);
      resolveCancelPromise(cancelResult);
    }
    return cancelPromise;
  }
  function cancel2Algorithm(reason) {
    canceled2 = true;
    reason2 = reason;
    if (canceled1) {
      const compositeReason = CreateArrayFromList([reason1, reason2]);
      const cancelResult = ReadableStreamCancel(stream, compositeReason);
      resolveCancelPromise(cancelResult);
    }
    return cancelPromise;
  }
  function startAlgorithm() {
  }
  branch1 = CreateReadableStream(startAlgorithm, pullAlgorithm, cancel1Algorithm);
  branch2 = CreateReadableStream(startAlgorithm, pullAlgorithm, cancel2Algorithm);
  uponRejection(readerClosedPromise(reader), (r) => {
    ReadableStreamDefaultControllerError(branch1._readableStreamController, r);
    ReadableStreamDefaultControllerError(branch2._readableStreamController, r);
    if (!canceled1 || !canceled2) {
      resolveCancelPromise(void 0);
    }
    return null;
  });
  return [branch1, branch2];
}
function ReadableByteStreamTee(stream) {
  let reader = AcquireReadableStreamDefaultReader(stream);
  let reading = false;
  let readAgainForBranch1 = false;
  let readAgainForBranch2 = false;
  let canceled1 = false;
  let canceled2 = false;
  let reason1;
  let reason2;
  let branch1;
  let branch2;
  let resolveCancelPromise;
  const cancelPromise = newPromise((resolve) => {
    resolveCancelPromise = resolve;
  });
  function forwardReaderError(thisReader) {
    uponRejection(readerClosedPromise(thisReader), (r) => {
      if (thisReader !== reader) {
        return null;
      }
      ReadableByteStreamControllerError(branch1._readableStreamController, r);
      ReadableByteStreamControllerError(branch2._readableStreamController, r);
      if (!canceled1 || !canceled2) {
        resolveCancelPromise(void 0);
      }
      return null;
    });
  }
  function pullWithDefaultReader() {
    if (IsReadableStreamBYOBReader(reader)) {
      ReadableStreamReaderGenericRelease(reader);
      reader = AcquireReadableStreamDefaultReader(stream);
      forwardReaderError(reader);
    }
    const readRequest = {
      _chunkSteps: (chunk) => {
        _queueMicrotask(() => {
          readAgainForBranch1 = false;
          readAgainForBranch2 = false;
          const chunk1 = chunk;
          let chunk2 = chunk;
          if (!canceled1 && !canceled2) {
            try {
              chunk2 = CloneAsUint8Array(chunk);
            } catch (cloneE) {
              ReadableByteStreamControllerError(branch1._readableStreamController, cloneE);
              ReadableByteStreamControllerError(branch2._readableStreamController, cloneE);
              resolveCancelPromise(ReadableStreamCancel(stream, cloneE));
              return;
            }
          }
          if (!canceled1) {
            ReadableByteStreamControllerEnqueue(branch1._readableStreamController, chunk1);
          }
          if (!canceled2) {
            ReadableByteStreamControllerEnqueue(branch2._readableStreamController, chunk2);
          }
          reading = false;
          if (readAgainForBranch1) {
            pull1Algorithm();
          } else if (readAgainForBranch2) {
            pull2Algorithm();
          }
        });
      },
      _closeSteps: () => {
        reading = false;
        if (!canceled1) {
          ReadableByteStreamControllerClose(branch1._readableStreamController);
        }
        if (!canceled2) {
          ReadableByteStreamControllerClose(branch2._readableStreamController);
        }
        if (branch1._readableStreamController._pendingPullIntos.length > 0) {
          ReadableByteStreamControllerRespond(branch1._readableStreamController, 0);
        }
        if (branch2._readableStreamController._pendingPullIntos.length > 0) {
          ReadableByteStreamControllerRespond(branch2._readableStreamController, 0);
        }
        if (!canceled1 || !canceled2) {
          resolveCancelPromise(void 0);
        }
      },
      _errorSteps: () => {
        reading = false;
      }
    };
    ReadableStreamDefaultReaderRead(reader, readRequest);
  }
  function pullWithBYOBReader(view, forBranch2) {
    if (IsReadableStreamDefaultReader(reader)) {
      ReadableStreamReaderGenericRelease(reader);
      reader = AcquireReadableStreamBYOBReader(stream);
      forwardReaderError(reader);
    }
    const byobBranch = forBranch2 ? branch2 : branch1;
    const otherBranch = forBranch2 ? branch1 : branch2;
    const readIntoRequest = {
      _chunkSteps: (chunk) => {
        _queueMicrotask(() => {
          readAgainForBranch1 = false;
          readAgainForBranch2 = false;
          const byobCanceled = forBranch2 ? canceled2 : canceled1;
          const otherCanceled = forBranch2 ? canceled1 : canceled2;
          if (!otherCanceled) {
            let clonedChunk;
            try {
              clonedChunk = CloneAsUint8Array(chunk);
            } catch (cloneE) {
              ReadableByteStreamControllerError(byobBranch._readableStreamController, cloneE);
              ReadableByteStreamControllerError(otherBranch._readableStreamController, cloneE);
              resolveCancelPromise(ReadableStreamCancel(stream, cloneE));
              return;
            }
            if (!byobCanceled) {
              ReadableByteStreamControllerRespondWithNewView(byobBranch._readableStreamController, chunk);
            }
            ReadableByteStreamControllerEnqueue(otherBranch._readableStreamController, clonedChunk);
          } else if (!byobCanceled) {
            ReadableByteStreamControllerRespondWithNewView(byobBranch._readableStreamController, chunk);
          }
          reading = false;
          if (readAgainForBranch1) {
            pull1Algorithm();
          } else if (readAgainForBranch2) {
            pull2Algorithm();
          }
        });
      },
      _closeSteps: (chunk) => {
        reading = false;
        const byobCanceled = forBranch2 ? canceled2 : canceled1;
        const otherCanceled = forBranch2 ? canceled1 : canceled2;
        if (!byobCanceled) {
          ReadableByteStreamControllerClose(byobBranch._readableStreamController);
        }
        if (!otherCanceled) {
          ReadableByteStreamControllerClose(otherBranch._readableStreamController);
        }
        if (chunk !== void 0) {
          if (!byobCanceled) {
            ReadableByteStreamControllerRespondWithNewView(byobBranch._readableStreamController, chunk);
          }
          if (!otherCanceled && otherBranch._readableStreamController._pendingPullIntos.length > 0) {
            ReadableByteStreamControllerRespond(otherBranch._readableStreamController, 0);
          }
        }
        if (!byobCanceled || !otherCanceled) {
          resolveCancelPromise(void 0);
        }
      },
      _errorSteps: () => {
        reading = false;
      }
    };
    ReadableStreamBYOBReaderRead(reader, view, 1, readIntoRequest);
  }
  function pull1Algorithm() {
    if (reading) {
      readAgainForBranch1 = true;
      return promiseResolvedWith(void 0);
    }
    reading = true;
    const byobRequest = ReadableByteStreamControllerGetBYOBRequest(branch1._readableStreamController);
    if (byobRequest === null) {
      pullWithDefaultReader();
    } else {
      pullWithBYOBReader(byobRequest._view, false);
    }
    return promiseResolvedWith(void 0);
  }
  function pull2Algorithm() {
    if (reading) {
      readAgainForBranch2 = true;
      return promiseResolvedWith(void 0);
    }
    reading = true;
    const byobRequest = ReadableByteStreamControllerGetBYOBRequest(branch2._readableStreamController);
    if (byobRequest === null) {
      pullWithDefaultReader();
    } else {
      pullWithBYOBReader(byobRequest._view, true);
    }
    return promiseResolvedWith(void 0);
  }
  function cancel1Algorithm(reason) {
    canceled1 = true;
    reason1 = reason;
    if (canceled2) {
      const compositeReason = CreateArrayFromList([reason1, reason2]);
      const cancelResult = ReadableStreamCancel(stream, compositeReason);
      resolveCancelPromise(cancelResult);
    }
    return cancelPromise;
  }
  function cancel2Algorithm(reason) {
    canceled2 = true;
    reason2 = reason;
    if (canceled1) {
      const compositeReason = CreateArrayFromList([reason1, reason2]);
      const cancelResult = ReadableStreamCancel(stream, compositeReason);
      resolveCancelPromise(cancelResult);
    }
    return cancelPromise;
  }
  function startAlgorithm() {
    return;
  }
  branch1 = CreateReadableByteStream(startAlgorithm, pull1Algorithm, cancel1Algorithm);
  branch2 = CreateReadableByteStream(startAlgorithm, pull2Algorithm, cancel2Algorithm);
  forwardReaderError(reader);
  return [branch1, branch2];
}

// src/lib/readable-stream/readable-stream-like.ts
function isReadableStreamLike(stream) {
  return typeIsObject(stream) && typeof stream.getReader !== "undefined";
}

// src/lib/readable-stream/from.ts
function ReadableStreamFrom(source) {
  if (isReadableStreamLike(source)) {
    return ReadableStreamFromDefaultReader(source.getReader());
  }
  return ReadableStreamFromIterable(source);
}
function ReadableStreamFromIterable(asyncIterable) {
  let stream;
  const iteratorRecord = GetIterator(asyncIterable, "async");
  const startAlgorithm = noop;
  const onIterResult = (iterResult) => {
    if (!typeIsObject(iterResult)) {
      throw new TypeError("The promise returned by the iterator.next() method must fulfill with an object");
    }
    const done = iterResult.done;
    if (done) {
      ReadableStreamDefaultControllerClose(stream._readableStreamController);
    } else {
      const value = iterResult.value;
      ReadableStreamDefaultControllerEnqueue(stream._readableStreamController, value);
    }
  };
  function pullAlgorithm() {
    let nextResult;
    try {
      nextResult = IteratorNext(iteratorRecord);
    } catch (e) {
      return promiseRejectedWith(e);
    }
    const nextPromise = promiseResolvedWith(nextResult);
    return transformPromiseWith(nextPromise, onIterResult);
  }
  function cancelAlgorithm(reason) {
    const iterator = iteratorRecord.iterator;
    let returnMethod;
    try {
      returnMethod = GetMethod(iterator, "return");
    } catch (e) {
      return promiseRejectedWith(e);
    }
    if (returnMethod === void 0) {
      return promiseResolvedWith(void 0);
    }
    const returnPromise = promiseCall(returnMethod, iterator, [reason]);
    return transformPromiseWith(returnPromise, (iterResult) => {
      if (!typeIsObject(iterResult)) {
        throw new TypeError("The promise returned by the iterator.return() method must fulfill with an object");
      }
      return void 0;
    });
  }
  stream = CreateReadableStream(startAlgorithm, pullAlgorithm, cancelAlgorithm, 0);
  return stream;
}
function ReadableStreamFromDefaultReader(reader) {
  let stream;
  const startAlgorithm = noop;
  const onReadResult = (readResult) => {
    if (!typeIsObject(readResult)) {
      throw new TypeError("The promise returned by the reader.read() method must fulfill with an object");
    }
    if (readResult.done) {
      ReadableStreamDefaultControllerClose(stream._readableStreamController);
    } else {
      const value = readResult.value;
      ReadableStreamDefaultControllerEnqueue(stream._readableStreamController, value);
    }
  };
  function pullAlgorithm() {
    let readPromise;
    try {
      readPromise = reader.read();
    } catch (e) {
      return promiseRejectedWith(e);
    }
    return transformPromiseWith(readPromise, onReadResult);
  }
  function cancelAlgorithm(reason) {
    try {
      return promiseResolvedWith(reader.cancel(reason));
    } catch (e) {
      return promiseRejectedWith(e);
    }
  }
  stream = CreateReadableStream(startAlgorithm, pullAlgorithm, cancelAlgorithm, 0);
  return stream;
}

// src/lib/validators/underlying-source.ts
function convertUnderlyingDefaultOrByteSource(source, context) {
  assertDictionary(source, context);
  const original = source;
  const autoAllocateChunkSize = original?.autoAllocateChunkSize;
  const cancel = original?.cancel;
  const pull = original?.pull;
  const start = original?.start;
  const type = original?.type;
  return {
    autoAllocateChunkSize: autoAllocateChunkSize === void 0 ? void 0 : convertUnsignedLongLongWithEnforceRange(
      autoAllocateChunkSize,
      `${context} has member 'autoAllocateChunkSize' that`
    ),
    cancel: cancel === void 0 ? void 0 : convertUnderlyingSourceCancelCallback(cancel, original, `${context} has member 'cancel' that`),
    pull: pull === void 0 ? void 0 : convertUnderlyingSourcePullCallback(pull, original, `${context} has member 'pull' that`),
    start: start === void 0 ? void 0 : convertUnderlyingSourceStartCallback(start, original, `${context} has member 'start' that`),
    type: type === void 0 ? void 0 : convertReadableStreamType(type, `${context} has member 'type' that`)
  };
}
function convertUnderlyingSourceCancelCallback(fn, original, context) {
  assertFunction(fn, context);
  return (reason) => promiseCall(fn, original, [reason]);
}
function convertUnderlyingSourcePullCallback(fn, original, context) {
  assertFunction(fn, context);
  return (controller) => promiseCall(fn, original, [controller]);
}
function convertUnderlyingSourceStartCallback(fn, original, context) {
  assertFunction(fn, context);
  return (controller) => reflectCall(fn, original, [controller]);
}
function convertReadableStreamType(type, context) {
  type = `${type}`;
  if (type !== "bytes") {
    throw new TypeError(`${context} '${type}' is not a valid enumeration value for ReadableStreamType`);
  }
  return type;
}

// src/lib/validators/iterator-options.ts
function convertIteratorOptions(options, context) {
  assertDictionary(options, context);
  const preventCancel = options?.preventCancel;
  return { preventCancel: Boolean(preventCancel) };
}

// src/lib/validators/pipe-options.ts
function convertPipeOptions(options, context) {
  assertDictionary(options, context);
  const preventAbort = options?.preventAbort;
  const preventCancel = options?.preventCancel;
  const preventClose = options?.preventClose;
  const signal = options?.signal;
  if (signal !== void 0) {
    assertAbortSignal(signal, `${context} has member 'signal' that`);
  }
  return {
    preventAbort: Boolean(preventAbort),
    preventCancel: Boolean(preventCancel),
    preventClose: Boolean(preventClose),
    signal
  };
}
function assertAbortSignal(signal, context) {
  if (!isAbortSignal(signal)) {
    throw new TypeError(`${context} is not an AbortSignal.`);
  }
}

// src/lib/validators/readable-writable-pair.ts
function convertReadableWritablePair(pair, context) {
  assertDictionary(pair, context);
  const readable = pair?.readable;
  assertRequiredField(readable, "readable", "ReadableWritablePair");
  assertReadableStream(readable, `${context} has member 'readable' that`);
  const writable = pair?.writable;
  assertRequiredField(writable, "writable", "ReadableWritablePair");
  assertWritableStream(writable, `${context} has member 'writable' that`);
  return { readable, writable };
}

// src/lib/readable-stream.ts
var ReadableStream7 = class {
  constructor(rawUnderlyingSource = {}, rawStrategy = {}) {
    if (rawUnderlyingSource === void 0) {
      rawUnderlyingSource = null;
    } else {
      assertObject(rawUnderlyingSource, "First parameter");
    }
    const strategy = convertQueuingStrategy(rawStrategy, "Second parameter");
    const underlyingSource = convertUnderlyingDefaultOrByteSource(rawUnderlyingSource, "First parameter");
    InitializeReadableStream(this);
    if (underlyingSource.type === "bytes") {
      if (strategy.size !== void 0) {
        throw new RangeError("The strategy for a byte stream cannot have a size function");
      }
      const highWaterMark = ExtractHighWaterMark(strategy, 0);
      SetUpReadableByteStreamControllerFromUnderlyingSource(
        this,
        underlyingSource,
        highWaterMark
      );
    } else {
      const sizeAlgorithm = ExtractSizeAlgorithm(strategy);
      const highWaterMark = ExtractHighWaterMark(strategy, 1);
      SetUpReadableStreamDefaultControllerFromUnderlyingSource(
        this,
        underlyingSource,
        highWaterMark,
        sizeAlgorithm
      );
    }
  }
  /**
   * Whether or not the readable stream is locked to a {@link ReadableStreamDefaultReader | reader}.
   */
  get locked() {
    if (!IsReadableStream(this)) {
      throw streamBrandCheckException2("locked");
    }
    return IsReadableStreamLocked(this);
  }
  /**
   * Cancels the stream, signaling a loss of interest in the stream by a consumer.
   *
   * The supplied `reason` argument will be given to the underlying source's {@link UnderlyingSource.cancel | cancel()}
   * method, which might or might not use it.
   */
  cancel(reason = void 0) {
    if (!IsReadableStream(this)) {
      return promiseRejectedWith(streamBrandCheckException2("cancel"));
    }
    if (IsReadableStreamLocked(this)) {
      return promiseRejectedWith(new TypeError("Cannot cancel a stream that already has a reader"));
    }
    return ReadableStreamCancel(this, reason);
  }
  getReader(rawOptions = void 0) {
    if (!IsReadableStream(this)) {
      throw streamBrandCheckException2("getReader");
    }
    const options = convertReaderOptions(rawOptions, "First parameter");
    if (options.mode === void 0) {
      return AcquireReadableStreamDefaultReader(this);
    }
    return AcquireReadableStreamBYOBReader(this);
  }
  pipeThrough(rawTransform, rawOptions = {}) {
    if (!IsReadableStream(this)) {
      throw streamBrandCheckException2("pipeThrough");
    }
    assertRequiredArgument(rawTransform, 1, "pipeThrough");
    const transform = convertReadableWritablePair(rawTransform, "First parameter");
    const options = convertPipeOptions(rawOptions, "Second parameter");
    if (IsReadableStreamLocked(this)) {
      throw new TypeError("ReadableStream.prototype.pipeThrough cannot be used on a locked ReadableStream");
    }
    if (IsWritableStreamLocked(transform.writable)) {
      throw new TypeError("ReadableStream.prototype.pipeThrough cannot be used on a locked WritableStream");
    }
    const promise = ReadableStreamPipeTo(this, transform.writable, options.preventClose, options.preventAbort, options.preventCancel, options.signal);
    setPromiseIsHandledToTrue(promise);
    return transform.readable;
  }
  pipeTo(destination, rawOptions = {}) {
    if (!IsReadableStream(this)) {
      return promiseRejectedWith(streamBrandCheckException2("pipeTo"));
    }
    if (destination === void 0) {
      return promiseRejectedWith(`Parameter 1 is required in 'pipeTo'.`);
    }
    if (!IsWritableStream(destination)) {
      return promiseRejectedWith(new TypeError(`ReadableStream.prototype.pipeTo's first argument must be a WritableStream`));
    }
    let options;
    try {
      options = convertPipeOptions(rawOptions, "Second parameter");
    } catch (e) {
      return promiseRejectedWith(e);
    }
    if (IsReadableStreamLocked(this)) {
      return promiseRejectedWith(new TypeError("ReadableStream.prototype.pipeTo cannot be used on a locked ReadableStream"));
    }
    if (IsWritableStreamLocked(destination)) {
      return promiseRejectedWith(new TypeError("ReadableStream.prototype.pipeTo cannot be used on a locked WritableStream"));
    }
    return ReadableStreamPipeTo(this, destination, options.preventClose, options.preventAbort, options.preventCancel, options.signal);
  }
  /**
   * Tees this readable stream, returning a two-element array containing the two resulting branches as
   * new {@link ReadableStream} instances.
   *
   * Teeing a stream will lock it, preventing any other consumer from acquiring a reader.
   * To cancel the stream, cancel both of the resulting branches; a composite cancellation reason will then be
   * propagated to the stream's underlying source.
   *
   * Note that the chunks seen in each branch will be the same object. If the chunks are not immutable,
   * this could allow interference between the two branches.
   */
  tee() {
    if (!IsReadableStream(this)) {
      throw streamBrandCheckException2("tee");
    }
    const branches = ReadableStreamTee(this, false);
    return CreateArrayFromList(branches);
  }
  values(rawOptions = void 0) {
    if (!IsReadableStream(this)) {
      throw streamBrandCheckException2("values");
    }
    const options = convertIteratorOptions(rawOptions, "First parameter");
    return AcquireReadableStreamAsyncIterator(this, options.preventCancel);
  }
  [SymbolAsyncIterator](options) {
    return this.values(options);
  }
  /**
   * Creates a new ReadableStream wrapping the provided iterable or async iterable.
   *
   * This can be used to adapt various kinds of objects into a readable stream,
   * such as an array, an async generator, or a Node.js readable stream.
   */
  static from(asyncIterable) {
    assertObject(asyncIterable, "First parameter");
    return ReadableStreamFrom(asyncIterable);
  }
};
Object.defineProperties(ReadableStream7, {
  from: { enumerable: true }
});
Object.defineProperties(ReadableStream7.prototype, {
  cancel: { enumerable: true },
  getReader: { enumerable: true },
  pipeThrough: { enumerable: true },
  pipeTo: { enumerable: true },
  tee: { enumerable: true },
  values: { enumerable: true },
  locked: { enumerable: true }
});
setFunctionName(ReadableStream7.from, "from");
setFunctionName(ReadableStream7.prototype.cancel, "cancel");
setFunctionName(ReadableStream7.prototype.getReader, "getReader");
setFunctionName(ReadableStream7.prototype.pipeThrough, "pipeThrough");
setFunctionName(ReadableStream7.prototype.pipeTo, "pipeTo");
setFunctionName(ReadableStream7.prototype.tee, "tee");
setFunctionName(ReadableStream7.prototype.values, "values");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ReadableStream7.prototype, Symbol.toStringTag, {
    value: "ReadableStream",
    configurable: true
  });
}
Object.defineProperty(ReadableStream7.prototype, SymbolAsyncIterator, {
  value: ReadableStream7.prototype.values,
  writable: true,
  configurable: true
});
function CreateReadableStream(startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark = 1, sizeAlgorithm = defaultSizeAlgorithm) {
  const stream = Object.create(ReadableStream7.prototype);
  InitializeReadableStream(stream);
  const controller = Object.create(ReadableStreamDefaultController.prototype);
  SetUpReadableStreamDefaultController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, highWaterMark, sizeAlgorithm);
  return stream;
}
function CreateReadableByteStream(startAlgorithm, pullAlgorithm, cancelAlgorithm) {
  const stream = Object.create(ReadableStream7.prototype);
  InitializeReadableStream(stream);
  const controller = Object.create(ReadableByteStreamController.prototype);
  SetUpReadableByteStreamController(stream, controller, startAlgorithm, pullAlgorithm, cancelAlgorithm, 0, void 0);
  return stream;
}
function InitializeReadableStream(stream) {
  stream._state = "readable";
  stream._reader = void 0;
  stream._storedError = void 0;
  stream._disturbed = false;
}
function IsReadableStream(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_readableStreamController")) {
    return false;
  }
  return x instanceof ReadableStream7;
}
function IsReadableStreamLocked(stream) {
  if (stream._reader === void 0) {
    return false;
  }
  return true;
}
function ReadableStreamCancel(stream, reason) {
  stream._disturbed = true;
  if (stream._state === "closed") {
    return promiseResolvedWith(void 0);
  }
  if (stream._state === "errored") {
    return promiseRejectedWith(stream._storedError);
  }
  ReadableStreamClose(stream);
  const reader = stream._reader;
  if (reader !== void 0 && IsReadableStreamBYOBReader(reader)) {
    const readIntoRequests = reader._readIntoRequests;
    reader._readIntoRequests = new SimpleQueue();
    readIntoRequests.forEach((readIntoRequest) => {
      readIntoRequest._closeSteps(void 0);
    });
  }
  const sourceCancelPromise = stream._readableStreamController[CancelSteps](reason);
  return transformPromiseWith(sourceCancelPromise, noop);
}
function ReadableStreamClose(stream) {
  stream._state = "closed";
  const reader = stream._reader;
  if (reader === void 0) {
    return;
  }
  readerClosedPromiseResolve(reader);
  readerRunStateChangeListener(reader);
  if (IsReadableStreamDefaultReader(reader)) {
    const readRequests = reader._readRequests;
    reader._readRequests = new SimpleQueue();
    readRequests.forEach((readRequest) => {
      readRequest._closeSteps();
    });
  }
}
function ReadableStreamError(stream, e) {
  stream._state = "errored";
  stream._storedError = e;
  const reader = stream._reader;
  if (reader === void 0) {
    return;
  }
  readerClosedPromiseReject(reader, e);
  readerRunStateChangeListener(reader);
  if (IsReadableStreamDefaultReader(reader)) {
    ReadableStreamDefaultReaderErrorReadRequests(reader, e);
  } else {
    ReadableStreamBYOBReaderErrorReadIntoRequests(reader, e);
  }
}
function streamBrandCheckException2(name) {
  return new TypeError(`ReadableStream.prototype.${name} can only be used on a ReadableStream`);
}

// src/lib/validators/queuing-strategy-init.ts
function convertQueuingStrategyInit(init, context) {
  assertDictionary(init, context);
  const highWaterMark = init?.highWaterMark;
  assertRequiredField(highWaterMark, "highWaterMark", "QueuingStrategyInit");
  return {
    highWaterMark: convertUnrestrictedDouble(highWaterMark)
  };
}

// src/lib/byte-length-queuing-strategy.ts
var byteLengthSizeFunction = (chunk) => {
  return chunk.byteLength;
};
setFunctionName(byteLengthSizeFunction, "size");
var ByteLengthQueuingStrategy = class {
  constructor(options) {
    assertRequiredArgument(options, 1, "ByteLengthQueuingStrategy");
    options = convertQueuingStrategyInit(options, "First parameter");
    this._byteLengthQueuingStrategyHighWaterMark = options.highWaterMark;
  }
  /**
   * Returns the high water mark provided to the constructor.
   */
  get highWaterMark() {
    if (!IsByteLengthQueuingStrategy(this)) {
      throw byteLengthBrandCheckException("highWaterMark");
    }
    return this._byteLengthQueuingStrategyHighWaterMark;
  }
  /**
   * Measures the size of `chunk` by returning the value of its `byteLength` property.
   */
  get size() {
    if (!IsByteLengthQueuingStrategy(this)) {
      throw byteLengthBrandCheckException("size");
    }
    return byteLengthSizeFunction;
  }
};
Object.defineProperties(ByteLengthQueuingStrategy.prototype, {
  highWaterMark: { enumerable: true },
  size: { enumerable: true }
});
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(ByteLengthQueuingStrategy.prototype, Symbol.toStringTag, {
    value: "ByteLengthQueuingStrategy",
    configurable: true
  });
}
function byteLengthBrandCheckException(name) {
  return new TypeError(`ByteLengthQueuingStrategy.prototype.${name} can only be used on a ByteLengthQueuingStrategy`);
}
function IsByteLengthQueuingStrategy(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_byteLengthQueuingStrategyHighWaterMark")) {
    return false;
  }
  return x instanceof ByteLengthQueuingStrategy;
}

// src/lib/count-queuing-strategy.ts
var countSizeFunction = () => {
  return 1;
};
setFunctionName(countSizeFunction, "size");
var CountQueuingStrategy = class {
  constructor(options) {
    assertRequiredArgument(options, 1, "CountQueuingStrategy");
    options = convertQueuingStrategyInit(options, "First parameter");
    this._countQueuingStrategyHighWaterMark = options.highWaterMark;
  }
  /**
   * Returns the high water mark provided to the constructor.
   */
  get highWaterMark() {
    if (!IsCountQueuingStrategy(this)) {
      throw countBrandCheckException("highWaterMark");
    }
    return this._countQueuingStrategyHighWaterMark;
  }
  /**
   * Measures the size of `chunk` by always returning 1.
   * This ensures that the total queue size is a count of the number of chunks in the queue.
   */
  get size() {
    if (!IsCountQueuingStrategy(this)) {
      throw countBrandCheckException("size");
    }
    return countSizeFunction;
  }
};
Object.defineProperties(CountQueuingStrategy.prototype, {
  highWaterMark: { enumerable: true },
  size: { enumerable: true }
});
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(CountQueuingStrategy.prototype, Symbol.toStringTag, {
    value: "CountQueuingStrategy",
    configurable: true
  });
}
function countBrandCheckException(name) {
  return new TypeError(`CountQueuingStrategy.prototype.${name} can only be used on a CountQueuingStrategy`);
}
function IsCountQueuingStrategy(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_countQueuingStrategyHighWaterMark")) {
    return false;
  }
  return x instanceof CountQueuingStrategy;
}

// src/lib/validators/transformer.ts
function convertTransformer(original, context) {
  assertDictionary(original, context);
  const cancel = original?.cancel;
  const flush = original?.flush;
  const readableType = original?.readableType;
  const start = original?.start;
  const transform = original?.transform;
  const writableType = original?.writableType;
  return {
    cancel: cancel === void 0 ? void 0 : convertTransformerCancelCallback(cancel, original, `${context} has member 'cancel' that`),
    flush: flush === void 0 ? void 0 : convertTransformerFlushCallback(flush, original, `${context} has member 'flush' that`),
    readableType,
    start: start === void 0 ? void 0 : convertTransformerStartCallback(start, original, `${context} has member 'start' that`),
    transform: transform === void 0 ? void 0 : convertTransformerTransformCallback(transform, original, `${context} has member 'transform' that`),
    writableType
  };
}
function convertTransformerFlushCallback(fn, original, context) {
  assertFunction(fn, context);
  return (controller) => promiseCall(fn, original, [controller]);
}
function convertTransformerStartCallback(fn, original, context) {
  assertFunction(fn, context);
  return (controller) => reflectCall(fn, original, [controller]);
}
function convertTransformerTransformCallback(fn, original, context) {
  assertFunction(fn, context);
  return (chunk, controller) => promiseCall(fn, original, [chunk, controller]);
}
function convertTransformerCancelCallback(fn, original, context) {
  assertFunction(fn, context);
  return (reason) => promiseCall(fn, original, [reason]);
}

// src/lib/transform-stream.ts
var TransformStream = class {
  constructor(rawTransformer = {}, rawWritableStrategy = {}, rawReadableStrategy = {}) {
    if (rawTransformer === void 0) {
      rawTransformer = null;
    }
    const writableStrategy = convertQueuingStrategy(rawWritableStrategy, "Second parameter");
    const readableStrategy = convertQueuingStrategy(rawReadableStrategy, "Third parameter");
    const transformer = convertTransformer(rawTransformer, "First parameter");
    if (transformer.readableType !== void 0) {
      throw new RangeError("Invalid readableType specified");
    }
    if (transformer.writableType !== void 0) {
      throw new RangeError("Invalid writableType specified");
    }
    const readableHighWaterMark = ExtractHighWaterMark(readableStrategy, 0);
    const readableSizeAlgorithm = ExtractSizeAlgorithm(readableStrategy);
    const writableHighWaterMark = ExtractHighWaterMark(writableStrategy, 1);
    const writableSizeAlgorithm = ExtractSizeAlgorithm(writableStrategy);
    let startPromise_resolve;
    const startPromise = newPromise((resolve) => {
      startPromise_resolve = resolve;
    });
    InitializeTransformStream(this, startPromise, writableHighWaterMark, writableSizeAlgorithm, readableHighWaterMark, readableSizeAlgorithm);
    SetUpTransformStreamDefaultControllerFromTransformer(this, transformer);
    if (transformer.start !== void 0) {
      startPromise_resolve(transformer.start(this._transformStreamController));
    } else {
      startPromise_resolve(void 0);
    }
  }
  /**
   * The readable side of the transform stream.
   */
  get readable() {
    if (!IsTransformStream(this)) {
      throw streamBrandCheckException3("readable");
    }
    return this._readable;
  }
  /**
   * The writable side of the transform stream.
   */
  get writable() {
    if (!IsTransformStream(this)) {
      throw streamBrandCheckException3("writable");
    }
    return this._writable;
  }
};
Object.defineProperties(TransformStream.prototype, {
  readable: { enumerable: true },
  writable: { enumerable: true }
});
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(TransformStream.prototype, Symbol.toStringTag, {
    value: "TransformStream",
    configurable: true
  });
}
function InitializeTransformStream(stream, startPromise, writableHighWaterMark, writableSizeAlgorithm, readableHighWaterMark, readableSizeAlgorithm) {
  function startAlgorithm() {
    return startPromise;
  }
  function writeAlgorithm(chunk) {
    return TransformStreamDefaultSinkWriteAlgorithm(stream, chunk);
  }
  function abortAlgorithm(reason) {
    return TransformStreamDefaultSinkAbortAlgorithm(stream, reason);
  }
  function closeAlgorithm() {
    return TransformStreamDefaultSinkCloseAlgorithm(stream);
  }
  stream._writable = CreateWritableStream(
    startAlgorithm,
    writeAlgorithm,
    closeAlgorithm,
    abortAlgorithm,
    writableHighWaterMark,
    writableSizeAlgorithm
  );
  function pullAlgorithm() {
    return TransformStreamDefaultSourcePullAlgorithm(stream);
  }
  function cancelAlgorithm(reason) {
    return TransformStreamDefaultSourceCancelAlgorithm(stream, reason);
  }
  stream._readable = CreateReadableStream(
    startAlgorithm,
    pullAlgorithm,
    cancelAlgorithm,
    readableHighWaterMark,
    readableSizeAlgorithm
  );
  stream._backpressure = void 0;
  stream._backpressureChangePromise = void 0;
  stream._backpressureChangePromise_resolve = void 0;
  TransformStreamSetBackpressure(stream, true);
  stream._transformStreamController = void 0;
}
function IsTransformStream(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_transformStreamController")) {
    return false;
  }
  return x instanceof TransformStream;
}
function TransformStreamError(stream, e) {
  ReadableStreamDefaultControllerError(stream._readable._readableStreamController, e);
  TransformStreamErrorWritableAndUnblockWrite(stream, e);
}
function TransformStreamErrorWritableAndUnblockWrite(stream, e) {
  TransformStreamDefaultControllerClearAlgorithms(stream._transformStreamController);
  WritableStreamDefaultControllerErrorIfNeeded(stream._writable._writableStreamController, e);
  TransformStreamUnblockWrite(stream);
}
function TransformStreamUnblockWrite(stream) {
  if (stream._backpressure) {
    TransformStreamSetBackpressure(stream, false);
  }
}
function TransformStreamSetBackpressure(stream, backpressure) {
  if (stream._backpressureChangePromise !== void 0) {
    stream._backpressureChangePromise_resolve();
  }
  stream._backpressureChangePromise = newPromise((resolve) => {
    stream._backpressureChangePromise_resolve = resolve;
  });
  stream._backpressure = backpressure;
}
var TransformStreamDefaultController = class {
  constructor() {
    throw new TypeError("Illegal constructor");
  }
  /**
   * Returns the desired size to fill the readable side’s internal queue. It can be negative, if the queue is over-full.
   */
  get desiredSize() {
    if (!IsTransformStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException3("desiredSize");
    }
    const readableController = this._controlledTransformStream._readable._readableStreamController;
    return ReadableStreamDefaultControllerGetDesiredSize(readableController);
  }
  enqueue(chunk = void 0) {
    if (!IsTransformStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException3("enqueue");
    }
    TransformStreamDefaultControllerEnqueue(this, chunk);
  }
  /**
   * Errors both the readable side and the writable side of the controlled transform stream, making all future
   * interactions with it fail with the given error `e`. Any chunks queued for transformation will be discarded.
   */
  error(reason = void 0) {
    if (!IsTransformStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException3("error");
    }
    TransformStreamDefaultControllerError(this, reason);
  }
  /**
   * Closes the readable side and errors the writable side of the controlled transform stream. This is useful when the
   * transformer only needs to consume a portion of the chunks written to the writable side.
   */
  terminate() {
    if (!IsTransformStreamDefaultController(this)) {
      throw defaultControllerBrandCheckException3("terminate");
    }
    TransformStreamDefaultControllerTerminate(this);
  }
};
Object.defineProperties(TransformStreamDefaultController.prototype, {
  enqueue: { enumerable: true },
  error: { enumerable: true },
  terminate: { enumerable: true },
  desiredSize: { enumerable: true }
});
setFunctionName(TransformStreamDefaultController.prototype.enqueue, "enqueue");
setFunctionName(TransformStreamDefaultController.prototype.error, "error");
setFunctionName(TransformStreamDefaultController.prototype.terminate, "terminate");
if (typeof Symbol.toStringTag === "symbol") {
  Object.defineProperty(TransformStreamDefaultController.prototype, Symbol.toStringTag, {
    value: "TransformStreamDefaultController",
    configurable: true
  });
}
function IsTransformStreamDefaultController(x) {
  if (!typeIsObject(x)) {
    return false;
  }
  if (!Object.prototype.hasOwnProperty.call(x, "_controlledTransformStream")) {
    return false;
  }
  return x instanceof TransformStreamDefaultController;
}
function SetUpTransformStreamDefaultController(stream, controller, transformAlgorithm, flushAlgorithm, cancelAlgorithm) {
  controller._controlledTransformStream = stream;
  stream._transformStreamController = controller;
  controller._transformAlgorithm = transformAlgorithm;
  controller._flushAlgorithm = flushAlgorithm;
  controller._cancelAlgorithm = cancelAlgorithm;
  controller._transformRejectCallback = void 0;
  controller._finishPromise = void 0;
  controller._finishPromise_resolve = void 0;
  controller._finishPromise_reject = void 0;
}
function SetUpTransformStreamDefaultControllerFromTransformer(stream, transformer) {
  const controller = Object.create(TransformStreamDefaultController.prototype);
  let transformAlgorithm;
  let flushAlgorithm;
  let cancelAlgorithm;
  if (transformer.transform !== void 0) {
    transformAlgorithm = (chunk) => transformer.transform(chunk, controller);
  } else {
    transformAlgorithm = (chunk) => {
      try {
        TransformStreamDefaultControllerEnqueue(controller, chunk);
        return promiseResolvedWith(void 0);
      } catch (transformResultE) {
        return promiseRejectedWith(transformResultE);
      }
    };
  }
  if (transformer.flush !== void 0) {
    flushAlgorithm = () => transformer.flush(controller);
  } else {
    flushAlgorithm = () => promiseResolvedWith(void 0);
  }
  if (transformer.cancel !== void 0) {
    cancelAlgorithm = (reason) => transformer.cancel(reason);
  } else {
    cancelAlgorithm = () => promiseResolvedWith(void 0);
  }
  SetUpTransformStreamDefaultController(stream, controller, transformAlgorithm, flushAlgorithm, cancelAlgorithm);
}
function TransformStreamDefaultControllerClearAlgorithms(controller) {
  controller._transformAlgorithm = void 0;
  controller._flushAlgorithm = void 0;
  controller._cancelAlgorithm = void 0;
  controller._transformRejectCallback = void 0;
}
function TransformStreamDefaultControllerEnqueue(controller, chunk) {
  const stream = controller._controlledTransformStream;
  const readableController = stream._readable._readableStreamController;
  if (!ReadableStreamDefaultControllerCanCloseOrEnqueue(readableController)) {
    throw new TypeError("Readable side is not in a state that permits enqueue");
  }
  try {
    ReadableStreamDefaultControllerEnqueue(readableController, chunk);
  } catch (e) {
    TransformStreamErrorWritableAndUnblockWrite(stream, e);
    throw stream._readable._storedError;
  }
  const backpressure = ReadableStreamDefaultControllerHasBackpressure(readableController);
  if (backpressure !== stream._backpressure) {
    TransformStreamSetBackpressure(stream, true);
  }
}
function TransformStreamDefaultControllerError(controller, e) {
  TransformStreamError(controller._controlledTransformStream, e);
}
function TransformStreamDefaultControllerPerformTransform(controller, chunk) {
  let transformRejectCallback = controller._transformRejectCallback;
  if (transformRejectCallback === void 0) {
    transformRejectCallback = (r) => {
      TransformStreamError(controller._controlledTransformStream, r);
      throw r;
    };
    controller._transformRejectCallback = transformRejectCallback;
  }
  const transformPromise = controller._transformAlgorithm(chunk);
  return transformPromiseWith(transformPromise, void 0, transformRejectCallback);
}
function TransformStreamDefaultControllerTerminate(controller) {
  const stream = controller._controlledTransformStream;
  const readableController = stream._readable._readableStreamController;
  ReadableStreamDefaultControllerClose(readableController);
  const error = new TypeError("TransformStream terminated");
  TransformStreamErrorWritableAndUnblockWrite(stream, error);
}
function TransformStreamDefaultSinkWriteAlgorithm(stream, chunk) {
  const controller = stream._transformStreamController;
  if (stream._backpressure) {
    const backpressureChangePromise = stream._backpressureChangePromise;
    return transformPromiseWith(backpressureChangePromise, () => {
      const writable = stream._writable;
      const state = writable._state;
      if (state === "erroring") {
        throw writable._storedError;
      }
      return TransformStreamDefaultControllerPerformTransform(controller, chunk);
    });
  }
  return TransformStreamDefaultControllerPerformTransform(controller, chunk);
}
function TransformStreamDefaultSinkAbortAlgorithm(stream, reason) {
  const controller = stream._transformStreamController;
  if (controller._finishPromise !== void 0) {
    return controller._finishPromise;
  }
  const readable = stream._readable;
  controller._finishPromise = newPromise((resolve, reject) => {
    controller._finishPromise_resolve = resolve;
    controller._finishPromise_reject = reject;
  });
  const cancelPromise = controller._cancelAlgorithm(reason);
  TransformStreamDefaultControllerClearAlgorithms(controller);
  uponPromise(cancelPromise, () => {
    if (readable._state === "errored") {
      defaultControllerFinishPromiseReject(controller, readable._storedError);
    } else {
      ReadableStreamDefaultControllerError(readable._readableStreamController, reason);
      defaultControllerFinishPromiseResolve(controller);
    }
    return null;
  }, (r) => {
    ReadableStreamDefaultControllerError(readable._readableStreamController, r);
    defaultControllerFinishPromiseReject(controller, r);
    return null;
  });
  return controller._finishPromise;
}
function TransformStreamDefaultSinkCloseAlgorithm(stream) {
  const controller = stream._transformStreamController;
  if (controller._finishPromise !== void 0) {
    return controller._finishPromise;
  }
  const readable = stream._readable;
  controller._finishPromise = newPromise((resolve, reject) => {
    controller._finishPromise_resolve = resolve;
    controller._finishPromise_reject = reject;
  });
  const flushPromise = controller._flushAlgorithm();
  TransformStreamDefaultControllerClearAlgorithms(controller);
  uponPromise(flushPromise, () => {
    if (readable._state === "errored") {
      defaultControllerFinishPromiseReject(controller, readable._storedError);
    } else {
      ReadableStreamDefaultControllerClose(readable._readableStreamController);
      defaultControllerFinishPromiseResolve(controller);
    }
    return null;
  }, (r) => {
    ReadableStreamDefaultControllerError(readable._readableStreamController, r);
    defaultControllerFinishPromiseReject(controller, r);
    return null;
  });
  return controller._finishPromise;
}
function TransformStreamDefaultSourcePullAlgorithm(stream) {
  TransformStreamSetBackpressure(stream, false);
  return stream._backpressureChangePromise;
}
function TransformStreamDefaultSourceCancelAlgorithm(stream, reason) {
  const controller = stream._transformStreamController;
  if (controller._finishPromise !== void 0) {
    return controller._finishPromise;
  }
  const writable = stream._writable;
  controller._finishPromise = newPromise((resolve, reject) => {
    controller._finishPromise_resolve = resolve;
    controller._finishPromise_reject = reject;
  });
  const cancelPromise = controller._cancelAlgorithm(reason);
  TransformStreamDefaultControllerClearAlgorithms(controller);
  uponPromise(cancelPromise, () => {
    if (writable._state === "errored") {
      defaultControllerFinishPromiseReject(controller, writable._storedError);
    } else {
      WritableStreamDefaultControllerErrorIfNeeded(writable._writableStreamController, reason);
      TransformStreamUnblockWrite(stream);
      defaultControllerFinishPromiseResolve(controller);
    }
    return null;
  }, (r) => {
    WritableStreamDefaultControllerErrorIfNeeded(writable._writableStreamController, r);
    TransformStreamUnblockWrite(stream);
    defaultControllerFinishPromiseReject(controller, r);
    return null;
  });
  return controller._finishPromise;
}
function defaultControllerBrandCheckException3(name) {
  return new TypeError(`TransformStreamDefaultController.prototype.${name} can only be used on a TransformStreamDefaultController`);
}
function defaultControllerFinishPromiseResolve(controller) {
  if (controller._finishPromise_resolve === void 0) {
    return;
  }
  controller._finishPromise_resolve();
  controller._finishPromise_resolve = void 0;
  controller._finishPromise_reject = void 0;
}
function defaultControllerFinishPromiseReject(controller, reason) {
  if (controller._finishPromise_reject === void 0) {
    return;
  }
  setPromiseIsHandledToTrue(controller._finishPromise);
  controller._finishPromise_reject(reason);
  controller._finishPromise_resolve = void 0;
  controller._finishPromise_reject = void 0;
}
function streamBrandCheckException3(name) {
  return new TypeError(`TransformStream.prototype.${name} can only be used on a TransformStream`);
}

module.exports = {
  ByteLengthQueuingStrategy,
  CountQueuingStrategy,
  ReadableByteStreamController,
  ReadableStream: ReadableStream7,
  ReadableStreamBYOBReader,
  ReadableStreamBYOBRequest,
  ReadableStreamDefaultController,
  ReadableStreamDefaultReader,
  TransformStream,
  TransformStreamDefaultController,
  WritableStream: WritableStream2,
  WritableStreamDefaultController,
  WritableStreamDefaultWriter,
};
for (const [name, value] of Object.entries(module.exports)) Object.defineProperty(value, "name", { value: name, configurable: true });
