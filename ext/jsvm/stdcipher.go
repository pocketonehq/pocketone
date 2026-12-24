package jsvm

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/crypto/chacha20"
	"golang.org/x/crypto/chacha20poly1305"
)

// Ciphers for Node's createCipheriv and crypto.subtle: AES in CBC, ECB, CTR, GCM and key wrap, and ChaCha20-Poly1305.

func pbkdf2Key(h crypto.Hash, pass, salt []byte, rounds, size int) ([]byte, error) {
	return pbkdf2(h.New, pass, salt, rounds, size, func() bool { return false })
}

// cipherState is a cipher that takes its data in pieces.
type cipherState struct {
	mode    string
	encrypt bool
	pad     bool

	block cipher.BlockMode // cbc, ecb
	rest  []byte           // less than a block, or decrypting, the last one: it holds the padding

	stream cipher.Stream // ctr, gcm, chacha20-poly1305
	aead   cipher.AEAD
	nonce  []byte
	aad    []byte
	plain  []byte // the whole text, for the tag
	tag    []byte
	tagLen int
	done   bool
}

func (s *cipherState) JSSize() int64 { return 1024 + int64(cap(s.plain)+cap(s.aad)) }

var errCipherRoom = errors.New("out of memory: no room for the cipher's data")

// ecb is each block by itself.
type ecb struct {
	cipher.Block
	encrypt bool
}

func (e ecb) CryptBlocks(dst, src []byte) {
	for n := e.BlockSize(); len(src) > 0; dst, src = dst[n:], src[n:] {
		if e.encrypt {
			e.Encrypt(dst, src)
		} else {
			e.Decrypt(dst, src)
		}
	}
}

// cipherSpec is a cipher's mode, key size and iv size (-1: any) in bytes.
func cipherSpec(name string) (mode string, key, iv int, err error) {
	n := strings.ToLower(name)
	if n == "chacha20-poly1305" {
		return n, 32, 12, nil
	}
	n = strings.Replace(strings.TrimPrefix(n, "id-"), "aes", "aes-", 1)
	parts := strings.Split(strings.ReplaceAll(n, "--", "-"), "-")
	if len(parts) == 2 && parts[0] == "aes" { // aes256
		parts = append(parts, "cbc")
	}
	if len(parts) == 3 && parts[0] == "aes" {
		bits, _ := strconv.Atoi(parts[1])
		iv, ok := map[string]int{"cbc": 16, "ctr": 16, "gcm": -1, "ecb": 0}[parts[2]]
		if ok && (bits == 128 || bits == 192 || bits == 256) {
			return parts[2], bits / 8, iv, nil
		}
	}
	return "", 0, 0, cryptoError{"ERR_CRYPTO_UNKNOWN_CIPHER", "Unknown cipher"}
}

func newCipher(name string, key, iv []byte, encrypt bool, tagLen int) (*cipherState, error) {
	mode, keyLen, ivLen, err := cipherSpec(name)
	if err != nil {
		return nil, err
	}
	if len(key) != keyLen {
		return nil, cryptoError{"ERR_CRYPTO_INVALID_KEYLEN", "Invalid key length"}
	}
	if ivLen >= 0 && len(iv) != ivLen || ivLen < 0 && len(iv) == 0 {
		return nil, cryptoError{"ERR_CRYPTO_INVALID_IV", "Invalid initialization vector"}
	}
	s := &cipherState{mode: mode, encrypt: encrypt, pad: true, nonce: bytes.Clone(iv), tagLen: 16}
	if tagLen > 0 {
		s.tagLen = tagLen
	}
	if mode == "chacha20-poly1305" {
		c, err := chacha20.NewUnauthenticatedCipher(key, iv)
		if err != nil {
			return nil, err
		}
		c.SetCounter(1)
		s.stream = c
		s.aead, err = chacha20poly1305.New(key)
		return s, err
	}
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	switch mode {
	case "cbc":
		if s.block = cipher.NewCBCDecrypter(b, iv); encrypt {
			s.block = cipher.NewCBCEncrypter(b, iv)
		}
	case "ecb":
		s.block = ecb{b, encrypt}
	case "ctr":
		s.stream = cipher.NewCTR(b, iv)
	case "gcm":
		if tagLen > 0 && tagLen != 4 && tagLen != 8 && (tagLen < 12 || tagLen > 16) {
			return nil, cryptoError{"ERR_CRYPTO_INVALID_AUTH_TAG", fmt.Sprintf("Invalid authentication tag length: %d", tagLen)}
		}
		if s.aead, err = cipher.NewGCMWithNonceSize(b, len(iv)); err != nil {
			return nil, err
		}
		if len(iv) == 12 { // else the text comes with final: its first counter isn't known here
			s.stream = cipher.NewCTR(b, binary.BigEndian.AppendUint32(bytes.Clone(iv), 2))
		}
	}
	return s, nil
}

func (s *cipherState) update(in []byte, limit int64) ([]byte, error) {
	if s.done {
		return nil, cryptoError{"ERR_CRYPTO_INVALID_STATE", "Invalid state for operation update"}
	}
	if s.block == nil {
		if s.aead == nil {
			out := make([]byte, len(in))
			s.stream.XORKeyStream(out, in)
			return out, nil
		}
		if int64(len(s.plain)+len(in)) > limit {
			return nil, cryptoError{"ERR_OUT_OF_RANGE", fmt.Sprintf("the text is over this app's JS memory limit of %d bytes", limit)}
		}
		if s.stream == nil {
			s.plain = append(s.plain, in...)
			return nil, nil
		}
		out := make([]byte, len(in))
		s.stream.XORKeyStream(out, in)
		if s.encrypt {
			s.plain = append(s.plain, in...)
		} else {
			s.plain = append(s.plain, out...)
		}
		return out, nil
	}
	buf := append(s.rest, in...)
	n := len(buf) / 16 * 16
	if !s.encrypt && s.pad && n == len(buf) && n > 0 {
		n -= 16
	}
	out := make([]byte, n)
	s.block.CryptBlocks(out, buf[:n])
	s.rest = bytes.Clone(buf[n:])
	return out, nil
}

func (s *cipherState) final() ([]byte, error) {
	if s.done {
		return nil, cryptoError{"ERR_CRYPTO_INVALID_STATE", "Invalid state for operation final"}
	}
	s.done = true
	if s.block != nil {
		return s.finalBlock()
	}
	if s.aead == nil {
		return nil, nil
	}
	text := s.plain
	s.plain = nil
	bad := cryptoError{"", "Unsupported state or unable to authenticate data"}
	if s.stream == nil && !s.encrypt { // a nonce of another size: s.plain is the encrypted text
		// zeros encrypted are the key stream: Go's Open takes whole tags only
		out := s.aead.Seal(nil, s.nonce, make([]byte, len(text)), nil)[:len(text)]
		subtle.XORBytes(out, out, text)
		tag := s.aead.Seal(nil, s.nonce, out, s.aad)[len(text):]
		if s.tag == nil || subtle.ConstantTimeCompare(tag[:len(s.tag)], s.tag) != 1 {
			return nil, bad
		}
		return out, nil
	}
	sealed := s.aead.Seal(nil, s.nonce, text, s.aad)
	tag := sealed[len(text):]
	if s.encrypt {
		s.tag = tag[:s.tagLen]
		if s.stream == nil {
			return sealed[:len(text)], nil
		}
		return nil, nil
	}
	if s.tag == nil || subtle.ConstantTimeCompare(tag[:len(s.tag)], s.tag) != 1 {
		return nil, bad
	}
	return nil, nil
}

func (s *cipherState) finalBlock() ([]byte, error) {
	wrong := cryptoError{"ERR_OSSL_WRONG_FINAL_BLOCK_LENGTH", "error:1C80006B:Provider routines::wrong final block length"}
	if !s.pad {
		if len(s.rest) != 0 {
			return nil, wrong
		}
		return nil, nil
	}
	if s.encrypt {
		n := 16 - len(s.rest)
		out := append(s.rest, bytes.Repeat([]byte{byte(n)}, n)...)
		s.block.CryptBlocks(out, out)
		return out, nil
	}
	if len(s.rest) != 16 {
		return nil, wrong
	}
	out := make([]byte, 16)
	s.block.CryptBlocks(out, s.rest)
	n := int(out[15])
	if n < 1 || n > 16 || !bytes.Equal(out[16-n:], bytes.Repeat([]byte{byte(n)}, n)) {
		return nil, cryptoError{"ERR_OSSL_BAD_DECRYPT", "error:1C800064:Provider routines::bad decrypt"}
	}
	return out[:16-n], nil
}

func cipherOnce(name string, key, iv, data []byte, encrypt bool) ([]byte, error) {
	s, err := newCipher(name, key, iv, encrypt, 0)
	if err != nil {
		return nil, err
	}
	a, err := s.update(data, 1<<62)
	if err != nil {
		return nil, err
	}
	b, err := s.final()
	return append(a, b...), err
}

// aesWrap is AES key wrap (RFC 3394).
func aesWrap(key, data []byte, wrap bool) ([]byte, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	bad := cryptoError{"ERR_CRYPTO_OPERATION_FAILED", "AES key wrap failed: wrong key or damaged data"}
	if len(data)%8 != 0 || len(data) < 16 || !wrap && len(data) < 24 {
		return nil, bad
	}
	first := bytes.Repeat([]byte{0xa6}, 8)
	buf := make([]byte, 16)
	xor := func(t int) {
		binary.BigEndian.PutUint64(buf, binary.BigEndian.Uint64(buf)^uint64(t))
	}
	if wrap {
		out := append(slices.Clone(first), data...)
		n := len(data) / 8
		copy(buf, first)
		for j := range 6 {
			for i := 1; i <= n; i++ {
				copy(buf[8:], out[8*i:8*i+8])
				b.Encrypt(buf, buf)
				xor(n*j + i)
				copy(out[8*i:], buf[8:])
			}
		}
		copy(out, buf[:8])
		return out, nil
	}
	out := bytes.Clone(data)
	n := len(data)/8 - 1
	copy(buf, out[:8])
	for j := 5; j >= 0; j-- {
		for i := n; i >= 1; i-- {
			xor(n*j + i)
			copy(buf[8:], out[8*i:8*i+8])
			b.Decrypt(buf, buf)
			copy(out[8*i:], buf[8:])
		}
	}
	if subtle.ConstantTimeCompare(buf[:8], first) != 1 {
		return nil, bad
	}
	return out[8:], nil
}

// cipherAll is one whole call of crypto.subtle's: gcm and chacha have the tag at the end of the encrypted text.
func cipherAll(name string, key, iv, data, aad []byte, tagLen int, encrypt bool, limit int64) ([]byte, error) {
	if name == "aes-kw" {
		return aesWrap(key, data, encrypt)
	}
	s, err := newCipher(name, key, iv, encrypt, tagLen)
	if err != nil {
		return nil, err
	}
	s.aad = aad
	if s.aead != nil && !encrypt {
		if len(data) < tagLen {
			return nil, cryptoError{"ERR_CRYPTO_OPERATION_FAILED", "The provided data is too small"}
		}
		s.tag, data = data[len(data)-tagLen:], data[:len(data)-tagLen]
	}
	out, err := s.update(data, limit)
	if err != nil {
		return nil, err
	}
	last, err := s.final()
	if err != nil {
		return nil, err
	}
	out = append(out, last...)
	if s.aead != nil && encrypt {
		out = append(out, s.tag...)
	}
	return out, nil
}

func init() {
	ret := func(b []byte, err error) *cryptoResult {
		if err != nil {
			return cryptoFail(err)
		}
		return &cryptoResult{Data: b}
	}
	state := func(c *call) (*cipherState, error) {
		if v, ok := c.goValue(0); ok {
			if s, ok := v.Interface().(*cipherState); ok {
				return s, nil
			}
		}
		return nil, errWrongKey
	}
	stdFuncs["cipherNew"] = func(name string, k *cryptoKey, iv []byte, encrypt bool, tagLen int) (any, error) {
		key, ok := k.key.([]byte)
		if !ok {
			return cryptoFail(errWrongKey), nil
		}
		s, err := newCipher(name, key, iv, encrypt, tagLen)
		if err != nil {
			return cryptoFail(err), nil
		}
		return s, nil
	}
	stdNatives["cipherUpdate"] = func(c *call) (any, error) {
		s, err := state(c)
		if err != nil {
			return nil, err
		}
		b, free, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer free()
		if s.aead != nil && !c.vm.wasmRoom(int64(len(b))) { // it keeps the text, for the tag
			return nil, errCipherRoom
		}
		defer c.vm.resize(c.args[0], s)
		return ret(s.update(b, c.vm.cfg.MemoryLimit)), nil
	}
	stdFuncs["cipherFinal"] = func(s *cipherState) *cryptoResult { return ret(s.final()) }
	stdNatives["cipherSet"] = func(c *call) (any, error) { // (state, padding | aad | tag, value)
		s, err := state(c)
		if err != nil {
			return nil, err
		}
		if c.str(1) == "padding" {
			s.pad = c.truthy(2)
			return nil, nil
		}
		b, free, err := c.view(2)
		if err != nil {
			return nil, err
		}
		defer free()
		if c.str(1) == "aad" {
			if !c.vm.wasmRoom(int64(len(b))) {
				return nil, errCipherRoom
			}
			s.aad = append(s.aad, b...)
			c.vm.resize(c.args[0], s)
		} else {
			s.tag = bytes.Clone(b)
		}
		return nil, nil
	}
	stdFuncs["cipherTag"] = func(s *cipherState) *cryptoResult { return &cryptoResult{Data: s.tag, OK: s.done && s.encrypt} }
	stdFuncs["cipherAll"] = func(name string, k *cryptoKey, iv, data, aad []byte, tagLen int, encrypt bool) *cryptoResult {
		key, ok := k.key.([]byte)
		if !ok {
			return cryptoFail(errWrongKey)
		}
		return ret(cipherAll(name, key, iv, data, aad, tagLen, encrypt, 1<<31))
	}
	stdNatives["cipherInfo"] = func(c *call) (any, error) {
		mode, key, iv, err := cipherSpec(c.str(0))
		if err != nil {
			return nil, nil
		}
		return c.vm.jsPlain([]any{mode, key, iv})
	}
}
