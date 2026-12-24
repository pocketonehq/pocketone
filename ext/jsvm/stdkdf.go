package jsvm

import (
	"context"
	"crypto/hkdf"
	"crypto/hmac"
	"encoding/binary"
	"errors"
	"hash"
	"time"

	"golang.org/x/crypto/scrypt"
)

// Key derivation for Node's crypto module. It is slow by design, and JS picks how slow: pbkdf2 looks at the call's
// limits as it goes, scrypt can't be stopped once it runs, so its work is bounded instead. An app's calls off the loop
// run one at a time, so many of them take one core and one call's memory.

// scryptMaxWork bounds N * r * p * 128, the bytes one scrypt call goes through: a few seconds.
const scryptMaxWork = 1 << 30

type kdfParams struct {
	Op, Hash         string
	Pass, Salt, Info []byte
	N, R, P, Len     int // N is pbkdf2's iterations or scrypt's cost
}

type kdfResult struct {
	Code string `json:"code"`
	Data []byte `json:"data"`
}

var errKDFStopped = errors.New("key derivation stopped: the call it ran for is over its time limit or gone")

// kdf derives a key; stopped is asked every few thousand rounds of pbkdf2. A code is a Node error (std/crypto.js).
func kdf(k kdfParams, limit int64, stopped func() bool) (*kdfResult, error) {
	if int64(k.Len) > limit {
		return &kdfResult{Code: "ERR_CRYPTO_INVALID_KEYLEN"}, nil
	}
	if k.Op == "scrypt" {
		block := 128 * int64(k.R) // JS checked that N * r * 128 and p * r fit well within an int64
		if block*int64(k.N) > limit {
			return &kdfResult{Code: "memory"}, nil
		}
		if block*int64(k.N)*int64(k.P) > scryptMaxWork {
			return &kdfResult{Code: "work"}, nil
		}
		if k.Len == 0 {
			return &kdfResult{}, nil
		}
		if stopped() {
			return nil, errKDFStopped
		}
		b, err := scrypt.Key(k.Pass, k.Salt, k.N, k.R, k.P, k.Len)
		if err != nil {
			return &kdfResult{Code: "params"}, nil
		}
		return &kdfResult{Data: b}, nil
	}
	h, err := hashNamed(k.Hash)
	if err != nil {
		return nil, err
	}
	if k.Op == "hkdf" {
		if k.Len > 255*h().Size() {
			return &kdfResult{Code: "ERR_CRYPTO_INVALID_KEYLEN"}, nil
		}
		b, err := hkdf.Key(h, k.Pass, k.Salt, string(k.Info), k.Len)
		return &kdfResult{Data: b}, err
	}
	b, err := pbkdf2(h, k.Pass, k.Salt, k.N, k.Len, stopped)
	return &kdfResult{Data: b}, err
}

// pbkdf2 is crypto/pbkdf2's Key, stoppable.
func pbkdf2(h func() hash.Hash, pass, salt []byte, rounds, size int, stopped func() bool) ([]byte, error) {
	mac := hmac.New(h, pass)
	n := mac.Size()
	out := make([]byte, 0, (size+n-1)/n*n)
	u := make([]byte, n)
	left := 1
	for block := uint32(1); len(out) < size; block++ {
		mac.Reset()
		mac.Write(salt)
		mac.Write(binary.BigEndian.AppendUint32(nil, block))
		out = mac.Sum(out)
		t := out[len(out)-n:]
		copy(u, t)
		for i := 1; ; i++ {
			if left--; left == 0 {
				if stopped() {
					return nil, errKDFStopped
				}
				left = 4096
			}
			if i >= rounds {
				break
			}
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(u[:0])
			for j, x := range u {
				t[j] ^= x
			}
		}
	}
	return out[:size], nil
}

// slowTurn waits for the app's turn at a slow calculation: many of them at once take one core and one call's memory.
// The caller gives it back by receiving from vm.slow.
func (vm *VM) slowTurn(ctx context.Context) error {
	select {
	case vm.slow <- struct{}{}:
		return nil
	case <-ctx.Done():
		return errKDFStopped
	}
}

// kdfAsync is kdf as a plain Go function, for its .async: off the loop, one at a time for the app.
func (vm *VM) kdfAsync() any {
	return func(ctx context.Context, op, hash string, pass, salt, info []byte, n, r, p, size int) (*kdfResult, error) {
		if err := vm.slowTurn(ctx); err != nil {
			return nil, err
		}
		defer func() { <-vm.slow }()
		start := time.Now()
		return kdf(kdfParams{op, hash, pass, salt, info, n, r, p, size}, vm.cfg.MemoryLimit, func() bool {
			return ctx.Err() != nil || vm.cfg.TaskWall > 0 && time.Since(start) > vm.cfg.TaskWall
		})
	}
}

// kdfSync is kdf on the loop, under the running call's own limit.
func kdfSync(c *call) (any, error) {
	k := kdfParams{Op: c.str(0), Hash: c.str(1), N: c.num(5), R: c.num(6), P: c.num(7), Len: c.num(8)}
	for i, to := range []*[]byte{&k.Pass, &k.Salt, &k.Info} {
		b, free, err := c.view(2 + i)
		if err != nil {
			return nil, err
		}
		defer free()
		*to = b
	}
	return kdf(k, c.vm.cfg.MemoryLimit, func() bool { return c.vm.a.wallPassed(C.avm_now_ns()) })
}
