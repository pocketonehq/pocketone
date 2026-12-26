package jsvm

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"io"
	"iter"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"
)

// The work behind Node's zlib and CompressionStream (std/zlib.js): Go's own compressors behind zlib's interface, where
// each call takes some input and gives at most so much output.

// The modes and flush flags are Node's numbers (zlib.constants).
const (
	zDeflate = iota + 1
	zInflate
	zGzip
	zGunzip
	zDeflateRaw
	zInflateRaw
	zUnzip
	zBrotliDecode
	zBrotliEncode

	zFinish      = 4
	brotliFinish = 2
)

const (
	zNeedDict  = 2
	zDataError = -3
	zBufError  = -5
)

type zlibError struct {
	msg   string
	errno int
	code  string
}

func (e *zlibError) Error() string { return e.msg }

type zlibStream struct {
	mu     sync.Mutex
	mode   int
	level  int
	window int // brotli: LGWin
	dict   []byte
	huff   bool

	in     []byte // input not taken yet
	finish bool

	// compressing
	w interface {
		io.WriteCloser
		Flush() error
	}
	pending bytes.Buffer

	// decompressing: a Go decompressor pulls its input, so it runs as a coroutine that stops when it needs more
	next  func() (zlibEvent, bool)
	stop  func()
	yield func(zlibEvent) bool
	left  []byte // output the caller had no room for
	ended bool
	bad   *zlibError
	size  int64
}

type zlibEvent struct {
	out []byte // valid until the coroutine runs again
	err error  // nil with no out: more input, please
}

var errZlibStopped = errors.New("closed")

// zlibHandle is what JS holds. When it's collected the coroutine ends.
type zlibHandle struct{ z *zlibStream }

func (h *zlibHandle) JSSize() int64 { return h.z.size }

type zlibResult struct {
	Out   []byte
	Left  int // input bytes not used
	Msg   string
	Errno int
	Code  string
}

func newZlib(mode, level, window int, huffmanOnly bool, dict []byte) *zlibHandle {
	z := &zlibStream{mode: mode, level: level, window: window, huff: huffmanOnly, dict: dict}
	// about what each keeps in Go's memory
	switch mode {
	case zDeflate, zGzip, zDeflateRaw:
		z.size = 800 << 10
	case zBrotliEncode:
		z.size = 1<<20 + 2<<max(window, 16)
	case zBrotliDecode:
		z.size = 256 << 10
	default:
		z.size = 64 << 10
	}
	z.size += int64(len(dict))
	h := &zlibHandle{z}
	runtime.AddCleanup(h, func(z *zlibStream) { z.close() }, z)
	return h
}

func (z *zlibStream) close() {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.halt()
}

func (z *zlibStream) halt() {
	if z.stop != nil {
		z.stop()
	}
	z.w, z.next, z.stop, z.left, z.in, z.ended, z.bad = nil, nil, nil, nil, nil, false, nil
	z.pending = bytes.Buffer{}
}

// write takes in (nil with more: go on with the input it has) and gives at most room bytes.
func (z *zlibStream) write(flush int, in []byte, more bool, room int) (*zlibResult, error) {
	z.mu.Lock()
	defer z.mu.Unlock()
	if !more {
		z.in = in
	}
	var err error
	out := make([]byte, 0, room)
	switch z.mode {
	case zDeflate, zGzip, zDeflateRaw, zBrotliEncode:
		if !more {
			err = z.compress(flush)
		}
		out = append(out, z.pending.Next(room)...)
	default:
		z.finish = flush == zFinish || z.mode == zBrotliDecode && flush == brotliFinish
		out, err = z.decompress(out)
	}
	if err != nil {
		if e, ok := errors.AsType[*zlibError](err); ok {
			return &zlibResult{Msg: e.msg, Errno: e.errno, Code: e.code}, nil
		}
		return nil, err
	}
	return &zlibResult{Out: out, Left: len(z.in)}, nil
}

func (z *zlibStream) compress(flush int) (err error) {
	if z.w == nil {
		level := z.level
		if z.huff && level != 0 {
			level = flate.HuffmanOnly
		}
		switch z.mode {
		case zDeflate:
			z.w, err = zlib.NewWriterLevelDict(&z.pending, level, z.dict)
		case zDeflateRaw:
			z.w, err = flate.NewWriterDict(&z.pending, level, z.dict)
		case zGzip:
			z.w, err = gzip.NewWriterLevel(&z.pending, level)
		case zBrotliEncode:
			z.w = brotli.NewWriterOptions(&z.pending, brotli.WriterOptions{Quality: level, LGWin: z.window})
		}
		if err != nil {
			return err
		}
	}
	in := z.in
	z.in = nil
	if z.ended {
		return nil
	}
	if _, err := z.w.Write(in); err != nil {
		return err
	}
	last := zFinish
	if z.mode == zBrotliEncode {
		last = brotliFinish
	}
	switch flush {
	case 0:
		return nil
	case last:
		z.ended = true
		return z.w.Close()
	}
	return z.w.Flush()
}

func (z *zlibStream) decompress(out []byte) ([]byte, error) {
	if z.bad != nil {
		return nil, z.bad
	}
	if z.next == nil && !z.ended {
		z.next, z.stop = iter.Pull(z.run)
	}
	for {
		n := min(len(z.left), cap(out)-len(out))
		out = append(out, z.left[:n]...)
		z.left = z.left[n:]
		if len(out) == cap(out) || z.ended {
			return out, nil
		}
		ev, ok := z.next()
		switch {
		case !ok:
			z.ended = true
		case ev.err != nil:
			z.bad = z.explain(ev.err)
			z.ended = true
			return nil, z.bad
		case ev.out == nil:
			return out, nil
		default:
			z.left = ev.out
		}
	}
}

// Read and ReadByte give the decompressor its input. compress/flate takes a ByteReader byte by byte, so what follows
// the compressed data stays unread.
func (z *zlibStream) Read(p []byte) (int, error) {
	if err := z.fill(); err != nil {
		return 0, err
	}
	n := copy(p, z.in)
	z.in = z.in[n:]
	return n, nil
}

func (z *zlibStream) ReadByte() (byte, error) {
	if err := z.fill(); err != nil {
		return 0, err
	}
	b := z.in[0]
	z.in = z.in[1:]
	return b, nil
}

func (z *zlibStream) fill() error {
	for len(z.in) == 0 {
		if z.finish {
			return io.EOF
		}
		if !z.yield(zlibEvent{}) {
			return errZlibStopped
		}
	}
	return nil
}

// run is the coroutine.
func (z *zlibStream) run(yield func(zlibEvent) bool) {
	z.yield = yield
	err := z.members(yield)
	if err != nil && !errors.Is(err, errZlibStopped) {
		yield(zlibEvent{err: err})
	}
}

func (z *zlibStream) members(yield func(zlibEvent) bool) error {
	mode := z.mode
	if mode == zUnzip {
		if err := z.fill(); err != nil {
			return err
		}
		if mode = zInflate; z.in[0] == 0x1f {
			mode = zGunzip
		}
	}
	buf := make([]byte, 32<<10)
	for {
		sum, err := z.header(mode)
		if err != nil {
			return err
		}
		var r io.Reader
		switch mode {
		case zBrotliDecode:
			r = brotli.NewReader(z)
		case zInflateRaw, zInflate:
			r = flate.NewReaderDict(z, z.dict)
		default:
			r = flate.NewReader(z)
		}
		size := uint32(0)
		for err == nil {
			var n int
			n, err = r.Read(buf)
			if sum != nil {
				_, _ = sum.Write(buf[:n])
				size += uint32(n)
			}
			if n > 0 && !yield(zlibEvent{out: buf[:n]}) {
				return errZlibStopped
			}
		}
		if err != io.EOF {
			return err
		}
		switch mode {
		case zInflate:
			b, err := z.take(4)
			if err != nil {
				return err
			}
			if binary.BigEndian.Uint32(b) != sum.Sum32() {
				return dataError("incorrect data check")
			}
		case zGunzip:
			b, err := z.take(8)
			if err != nil {
				return err
			}
			if binary.LittleEndian.Uint32(b) != sum.Sum32() {
				return dataError("incorrect data check")
			}
			if binary.LittleEndian.Uint32(b[4:]) != size {
				return dataError("incorrect length check")
			}
			// another member may follow; zero bytes are padding
			if z.fill() == nil && z.in[0] != 0 {
				continue
			}
		}
		return nil
	}
}

func (z *zlibStream) take(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(z, b)
	return b, err
}

// header reads zlib's or gzip's header and gives the checksum its data ends with. Go's own readers for the two formats
// hold back the last data until they've seen the checksum, and wait for a whole header before they look at it.
func (z *zlibStream) header(mode int) (hash.Hash32, error) {
	if mode != zInflate && mode != zGunzip {
		return nil, nil
	}
	h, err := z.take(2)
	if err != nil {
		return nil, err
	}
	if mode == zInflate {
		switch {
		case (int(h[0])<<8|int(h[1]))%31 != 0:
			return nil, dataError("incorrect header check")
		case h[0]&15 != 8:
			return nil, dataError("unknown compression method")
		case h[0]>>4 > 7:
			return nil, dataError("invalid window size")
		}
		if h[1]&0x20 != 0 {
			id, err := z.take(4)
			if err != nil {
				return nil, err
			}
			if z.dict == nil {
				return nil, &zlibError{"Missing dictionary", zNeedDict, "Z_NEED_DICT"}
			}
			if binary.BigEndian.Uint32(id) != adler32.Checksum(z.dict) {
				return nil, &zlibError{"Bad dictionary", zNeedDict, "Z_NEED_DICT"}
			}
		}
		return adler32.New(), nil
	}
	if h[0] != 0x1f || h[1] != 0x8b {
		return nil, dataError("incorrect header check")
	}
	if h, err = z.take(8); err != nil {
		return nil, err
	}
	flags := h[1]
	switch {
	case h[0] != 8:
		return nil, dataError("unknown compression method")
	case flags&0xe0 != 0:
		return nil, dataError("unknown header flags set")
	}
	if flags&4 != 0 { // extra
		n, err := z.take(2)
		if err != nil {
			return nil, err
		}
		if _, err := z.take(int(binary.LittleEndian.Uint16(n))); err != nil {
			return nil, err
		}
	}
	for _, flag := range []byte{8, 16} { // name, comment
		for flags&flag != 0 {
			b, err := z.ReadByte()
			if err != nil {
				return nil, err
			}
			if b == 0 {
				break
			}
		}
	}
	if flags&2 != 0 { // the header's checksum
		if _, err := z.take(2); err != nil {
			return nil, err
		}
	}
	return crc32.NewIEEE(), nil
}

// brotliErrors are the format errors, numbered from -1 down.
var brotliErrors = []string{"EXUBERANT_NIBBLE", "RESERVED", "EXUBERANT_META_NIBBLE", "SIMPLE_HUFFMAN_ALPHABET",
	"SIMPLE_HUFFMAN_SAME", "CL_SPACE", "HUFFMAN_SPACE", "CONTEXT_MAP_REPEAT", "BLOCK_LENGTH_1", "BLOCK_LENGTH_2",
	"TRANSFORM", "DICTIONARY", "WINDOW_BITS", "PADDING_1", "PADDING_2", "DISTANCE"}

func dataError(msg string) *zlibError { return &zlibError{msg, zDataError, "Z_DATA_ERROR"} }

func (z *zlibStream) explain(err error) *zlibError {
	if e, ok := errors.AsType[*zlibError](err); ok {
		return e
	}
	switch {
	case errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF):
		return &zlibError{"unexpected end of file", zBufError, "Z_BUF_ERROR"}
	case z.mode == zBrotliDecode:
		name := strings.TrimPrefix(err.Error(), "brotli: ")
		return &zlibError{"Decompression failed", -1 - slices.Index(brotliErrors, name), "ERR__ERROR_FORMAT_" + name}
	}
	return dataError("invalid compressed data")
}

func init() {
	stdNatives["zlibNew"] = func(c *call) (any, error) { // (mode, level, window, huffmanOnly, dictionary)
		var dict []byte
		if b, free, err := c.view(4); err == nil {
			dict = bytes.Clone(b)
			free()
		}
		return newZlib(int(c.num(0)), int(c.num(1)), int(c.num(2)), c.truthy(3), dict), nil
	}
	stdFuncs["zlibWrite"] = func(_ context.Context, h *zlibHandle, flush int, in []byte, more bool, room int) (*zlibResult, error) {
		defer runtime.KeepAlive(h)
		return h.z.write(flush, in, more, room)
	}
	stdFuncs["zlibClose"] = func(h *zlibHandle) { h.z.close() }
	stdNatives["crc32"] = func(c *call) (any, error) { // (bytes, value)
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		var value float64 // not c.num: an int is too small for it on 32-bit platforms
		C.JS_ToFloat64(c.vm.ctx, &value, c.args[1])
		return crc32.Update(uint32(value), crc32.IEEETable, b), nil
	}
}
