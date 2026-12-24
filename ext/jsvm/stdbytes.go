package jsvm

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"
	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// Bytes between Go and JS, without going through arrays of numbers.

// bytesOf is a copy of the bytes behind an ArrayBuffer or a typed array.
func (vm *VM) bytesOf(v JSValue) ([]byte, bool) {
	b, free, ok := vm.viewBytes(v)
	if !ok {
		return nil, false
	}
	defer free()
	return append(make([]byte, 0, len(b)), b...), true
}

// viewBytes is the memory behind an ArrayBuffer or a typed array itself: valid until free, and only while no JS runs.
func (vm *VM) viewBytes(v JSValue) (b []byte, free func(), ok bool) {
	if C.avm_tag(v) != C.JS_TAG_OBJECT {
		return nil, nil, false
	}
	ctx := vm.ctx
	class := int32(lib.XJS_GetClassID(ctx.tls, v))
	free = func() {}
	off, n := uint64(0), uint64(0)
	buf := v
	word := int(unsafe.Sizeof(lib.Tsize_t(0)))
	out := ctx.scratch(4 * word)
	defer ctx.done(4 * word)
	typed := class >= lib.EJS_CLASS_UINT8C_ARRAY && class <= lib.EJS_CLASS_FLOAT64_ARRAY
	switch {
	case typed:
		buf = lib.XJS_GetTypedArrayBuffer(ctx.tls, ctx.p, v, out, out+uintptr(word), 0)
		if C.avm_is_exception(buf) != 0 {
			vm.free_(C.JS_GetException(ctx))
			return nil, nil, false
		}
		off, n = uint64(*(*lib.Tsize_t)(ptr(out))), uint64(*(*lib.Tsize_t)(ptr(out + uintptr(word))))
		free = func() { vm.free_(buf) }
	case class != lib.EJS_CLASS_ARRAY_BUFFER && class != lib.EJS_CLASS_SHARED_ARRAY_BUFFER:
		return nil, nil, false
	}
	size := out + uintptr(2*word)
	p := lib.XJS_GetArrayBuffer(ctx.tls, ctx.p, size, buf)
	total := uint64(*(*lib.Tsize_t)(ptr(size)))
	if C.JS_HasException(ctx) { // detached
		vm.free_(C.JS_GetException(ctx))
		free()
		return nil, nil, false
	}
	if !typed {
		n = total
	}
	if p == 0 || n == 0 || off+n > total {
		return nil, free, true
	}
	return unsafe.Slice((*byte)(ptr(p+uintptr(off))), int(n)), free, true
}

// newArrayBuffer copies b into a new ArrayBuffer.
func (vm *VM) newArrayBuffer(b []byte) JSValue {
	ctx := vm.ctx
	if len(b) == 0 {
		return lib.XJS_NewArrayBufferCopy(ctx.tls, ctx.p, 0, 0)
	}
	p := libc.Xmalloc(ctx.tls, lib.Tsize_t(len(b)))
	if p == 0 {
		return lib.XJS_ThrowOutOfMemory(ctx.tls, ctx.p)
	}
	defer libc.Xfree(ctx.tls, p)
	copy(unsafe.Slice((*byte)(ptr(p)), len(b)), b)
	return lib.XJS_NewArrayBufferCopy(ctx.tls, ctx.p, p, lib.Tsize_t(len(b)))
}

func hasBOM(b []byte) bool { return len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF }

// decodeUTF8 is the Encoding Standard's UTF-8 decoder: each bad sequence becomes one U+FFFD (Go gives one per byte).
func decodeUTF8(b []byte, ignoreBOM bool) string {
	if !ignoreBOM && hasBOM(b) {
		b = b[3:]
	}
	if utf8.Valid(b) {
		return string(b)
	}
	var out strings.Builder
	out.Grow(len(b) + 16)
	for i := 0; i < len(b); {
		if b[i] < 0x80 {
			out.WriteByte(b[i])
			i++
			continue
		}
		if r, n := utf8.DecodeRune(b[i:]); r != utf8.RuneError || n > 1 {
			out.WriteRune(r)
			i += n
			continue
		}
		out.WriteString("\uFFFD")
		i += max(1, badPrefix(b[i:]))
	}
	return out.String()
}

// badPrefix is how many bytes at the start of b begin a valid UTF-8 sequence that then breaks off.
func badPrefix(b []byte) int {
	lo, hi, need := byte(0x80), byte(0xBF), 0
	switch c := b[0]; {
	case c >= 0xC2 && c <= 0xDF:
		need = 1
	case c >= 0xE0 && c <= 0xEF:
		need = 2
		if c == 0xE0 {
			lo = 0xA0
		} else if c == 0xED {
			hi = 0x9F
		}
	case c >= 0xF0 && c <= 0xF4:
		need = 3
		if c == 0xF0 {
			lo = 0x90
		} else if c == 0xF4 {
			hi = 0x8F
		}
	default:
		return 1
	}
	n := 1
	for n <= need && n < len(b) && b[n] >= lo && b[n] <= hi {
		n++
		lo, hi = 0x80, 0xBF
	}
	return n
}

// incompleteUTF8 is how many bytes at the end of b start a sequence the next chunk may finish.
func incompleteUTF8(b []byte) int {
	for n := 1; n <= 3 && n <= len(b); n++ {
		c := b[len(b)-n]
		if c < 0x80 {
			return 0
		}
		if c >= 0xC0 {
			want := 2
			if c >= 0xF0 {
				want = 4
			} else if c >= 0xE0 {
				want = 3
			}
			if n < want && badPrefix(b[len(b)-n:]) == n && c >= 0xC2 && c <= 0xF4 {
				return n
			}
			return 0
		}
	}
	return 0
}

// jsUnits is a JS string's UTF-16 units; QuickJS hands a lone surrogate over as three bytes.
func jsUnits(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			out = append(out, uint16(s[i]))
			i++
			continue
		}
		if s[i] == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 {
			out = append(out, uint16(s[i]&15)<<12|uint16(s[i+1]&63)<<6|uint16(s[i+2]&63))
			i += 3
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		out = utf16.AppendRune(out, r)
		i += n
	}
	return out
}

// wellFormed replaces lone surrogates with U+FFFD: what UTF-8 encoding a JS string gives.
func wellFormed(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return string(utf16.Decode(jsUnits(s)))
}

// encodeString is Buffer.from(s, enc)'s bytes. Bad hex and base64 end or skip input, as in Node, never fail.
func encodeString(s, enc string) ([]byte, error) {
	switch enc {
	case "utf8":
		return []byte(wellFormed(s)), nil
	case "latin1":
		u := jsUnits(s)
		b := make([]byte, len(u))
		for i, c := range u {
			b[i] = byte(c)
		}
		return b, nil
	case "utf16le":
		u := jsUnits(s)
		b := make([]byte, 0, 2*len(u))
		for _, c := range u {
			b = append(b, byte(c), byte(c>>8))
		}
		return b, nil
	case "hex":
		n := 0
		for n+1 < len(s) && isHexDigit(rune(s[n])) && isHexDigit(rune(s[n+1])) {
			n += 2
		}
		return hex.DecodeString(s[:n])
	case "base64":
		clean := make([]byte, 0, len(s))
		for i := 0; i < len(s); i++ {
			switch c := s[i]; {
			case c == '=':
				i = len(s)
			case c == '-':
				clean = append(clean, '+')
			case c == '_':
				clean = append(clean, '/')
			case isAlpha(rune(c)) && c < 0x80 || isDigit(rune(c)) || c == '+' || c == '/':
				clean = append(clean, c)
			}
		}
		if len(clean)%4 == 1 {
			clean = clean[:len(clean)-1]
		}
		return base64.RawStdEncoding.DecodeString(string(clean))
	}
	return nil, fmt.Errorf("Unknown encoding: %s", enc)
}

// decodeBytes is buf.toString(enc).
func (vm *VM) decodeBytes(b []byte, enc string) (JSValue, error) {
	switch enc {
	case "utf8":
		return vm.str(decodeUTF8(b, true)), nil
	case "latin1":
		return vm.str(string(appendLatin1(make([]byte, 0, len(b)+len(b)/8), b))), nil
	case "ascii":
		c := make([]byte, len(b))
		for i, x := range b {
			c[i] = x & 0x7f
		}
		return vm.str(string(c)), nil
	case "utf16le":
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		}
		return vm.str(string(unitsToWTF8(u))), nil
	case "hex":
		return vm.str(hex.EncodeToString(b)), nil
	case "base64":
		return vm.str(base64.StdEncoding.EncodeToString(b)), nil
	case "base64url":
		return vm.str(base64.RawURLEncoding.EncodeToString(b)), nil
	}
	return C.avm_undefined(), fmt.Errorf("Unknown encoding: %s", enc)
}

// unitsToWTF8 keeps lone surrogates, as three bytes each: QuickJS turns those back into the same units.
func unitsToWTF8(u []uint16) []byte {
	out := make([]byte, 0, len(u)+8)
	for i := 0; i < len(u); i++ {
		c := rune(u[i])
		if utf16.IsSurrogate(c) {
			if i+1 < len(u) {
				if r := utf16.DecodeRune(c, rune(u[i+1])); r != utf8.RuneError {
					out = utf8.AppendRune(out, r)
					i++
					continue
				}
			}
			out = append(out, 0xE0|byte(c>>12), 0x80|byte(c>>6&63), 0x80|byte(c&63))
			continue
		}
		out = utf8.AppendRune(out, c)
	}
	return out
}

var errDecode = errors.New("The encoded data was not valid")

// decodeText is one TextDecoder.decode call without streaming: label is a name from the Encoding Standard.
func decodeText(b []byte, label string, fatal, ignoreBOM bool) (string, error) {
	if label == "utf-8" {
		if fatal && !utf8.Valid(b) {
			return "", errDecode
		}
		return decodeUTF8(b, ignoreBOM), nil
	}
	e, err := htmlindex.Get(label)
	if err != nil {
		return "", err
	}
	if !ignoreBOM && len(b) >= 2 {
		if (label == "utf-16le" && b[0] == 0xFF && b[1] == 0xFE) || (label == "utf-16be" && b[0] == 0xFE && b[1] == 0xFF) {
			b = b[2:]
		}
	}
	out, _, err := transform.Bytes(e.NewDecoder(), b)
	if err != nil {
		return "", errDecode
	}
	s := string(out)
	if fatal && strings.Contains(s, "\uFFFD") {
		return "", errDecode
	}
	return s, nil
}

// encodingName is the Encoding Standard's name for a label ("latin1" is "windows-1252").
func encodingName(label string) (string, error) {
	e, err := htmlindex.Get(strings.TrimSpace(label))
	if err != nil {
		return "", fmt.Errorf("The \"%s\" encoding is not supported", label)
	}
	return htmlindex.Name(e)
}

// forgivingBase64 is atob's decoder.
func forgivingBase64(s string) ([]byte, error) {
	s = strings.Map(func(c rune) rune {
		if strings.ContainsRune(" \t\n\f\r", c) {
			return -1
		}
		return c
	}, s)
	if len(s)%4 == 0 {
		s = strings.TrimSuffix(strings.TrimSuffix(s, "="), "=")
	}
	if len(s)%4 == 1 || strings.ContainsAny(s, "=\r\n") {
		return nil, base64.CorruptInputError(0)
	}
	return base64.RawStdEncoding.DecodeString(s)
}
