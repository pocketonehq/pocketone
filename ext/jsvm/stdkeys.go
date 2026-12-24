package jsvm

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// Keys, signatures and public-key encryption for Node's crypto and crypto.subtle (std/internal/keys.js), on Go's own
// crypto packages.

// cryptoKey is a key as JS holds it. key is a []byte (a secret), *rsa.PublicKey, *ecdsa.PublicKey, ed25519.PublicKey,
// *ecdh.PublicKey or the private key of one of those.
type cryptoKey struct{ key any }

func (k *cryptoKey) JSSize() int64 {
	b, _ := k.key.([]byte)
	return 1024 + int64(len(b))
}

// cryptoResult is what each call gives back. Code is a Node error code, "" when it worked.
type cryptoResult struct {
	Code, Message string
	Data          []byte
	OK            bool
	Key, Public   *cryptoKey
}

type cryptoError struct{ code, msg string }

func (e cryptoError) Error() string { return e.msg }

func cryptoFail(err error) *cryptoResult {
	if e, ok := errors.AsType[cryptoError](err); ok {
		return &cryptoResult{Code: e.code, Message: e.msg}
	}
	return &cryptoResult{Code: "ERR_CRYPTO_OPERATION_FAILED", Message: err.Error()}
}

func unsupported(format string, args ...any) error {
	return cryptoError{"ERR_CRYPTO_UNSUPPORTED_OPERATION", fmt.Sprintf(format, args...)}
}

var errWrongKey = cryptoError{"ERR_CRYPTO_INVALID_KEY_OBJECT_TYPE", "Invalid key object type for this operation"}

var cryptoHashes = map[string]crypto.Hash{
	"md5": crypto.MD5, "sha1": crypto.SHA1, "sha224": crypto.SHA224, "sha256": crypto.SHA256, "sha384": crypto.SHA384,
	"sha512": crypto.SHA512, "sha512224": crypto.SHA512_224, "sha512256": crypto.SHA512_256,
	"sha3256": crypto.SHA3_256, "sha3384": crypto.SHA3_384, "sha3512": crypto.SHA3_512,
}

// cryptoHash takes the names Node takes: "sha256", "SHA-256", "RSA-SHA256".
func cryptoHash(name string) (crypto.Hash, error) {
	n := strings.ToLower(name)
	n = strings.TrimPrefix(n, "rsa-")
	n = strings.NewReplacer("-", "", "/", "").Replace(n)
	if h, ok := cryptoHashes[n]; ok && h.Available() {
		return h, nil
	}
	return 0, cryptoError{"ERR_CRYPTO_INVALID_DIGEST", "Invalid digest: " + name}
}

func (k *cryptoKey) public() (any, error) {
	if s, ok := k.key.(interface{ Public() crypto.PublicKey }); ok {
		return s.Public(), nil
	}
	switch k.key.(type) {
	case []byte:
		return nil, errWrongKey
	}
	return k.key, nil
}

func (k *cryptoKey) private() bool {
	_, ok := k.key.(interface{ Public() crypto.PublicKey })
	return ok
}

// ---- reading and writing keys ----

// keyRead reads a key: format is pem, der, jwk or raw; kind, for der and raw, is pkcs1, spki, pkcs8 or sec1, or the
// curve's name.
func keyRead(format, kind string, data, passphrase []byte, private bool) (*cryptoKey, error) {
	bad := cryptoError{"ERR_OSSL_UNSUPPORTED", "Failed to read the key: unsupported or invalid data"}
	switch format {
	case "jwk":
		return keyFromJWK(data)
	case "raw":
		return keyFromRaw(kind, data, private)
	case "pem":
		for {
			var b *pem.Block
			if b, data = pem.Decode(data); b == nil {
				return nil, bad
			}
			switch b.Type {
			case "PRIVATE KEY":
				kind = "pkcs8"
			case "ENCRYPTED PRIVATE KEY":
				der, err := decryptPKCS8(b.Bytes, passphrase)
				if err != nil {
					return nil, err
				}
				b.Bytes, kind = der, "pkcs8"
			case "RSA PRIVATE KEY", "RSA PUBLIC KEY":
				kind = "pkcs1"
			case "EC PRIVATE KEY":
				kind = "sec1"
			case "PUBLIC KEY":
				kind = "spki"
			case "CERTIFICATE":
				kind = "cert"
			default:
				continue // EC PARAMETERS and the like
			}
			if private && (b.Type == "PUBLIC KEY" || b.Type == "RSA PUBLIC KEY" || b.Type == "CERTIFICATE") {
				return nil, bad
			}
			if x509.IsEncryptedPEMBlock(b) { //nolint:staticcheck // the old format, still in use
				if passphrase == nil {
					return nil, errNoPassphrase
				}
				der, err := x509.DecryptPEMBlock(b, passphrase) //nolint:staticcheck
				if err != nil {
					return nil, errBadDecrypt
				}
				b.Bytes = der
			}
			return keyFromDER(kind, b.Bytes, strings.Contains(b.Type, "PRIVATE"))
		}
	}
	if kind == "pkcs8" && passphrase != nil {
		der, err := decryptPKCS8(data, passphrase)
		if err != nil {
			return nil, err
		}
		data = der
	}
	return keyFromDER(kind, data, private)
}

func keyFromDER(kind string, der []byte, private bool) (*cryptoKey, error) {
	var k any
	var err error
	switch kind {
	case "pkcs8":
		k, err = x509.ParsePKCS8PrivateKey(der)
	case "sec1":
		k, err = x509.ParseECPrivateKey(der)
	case "pkcs1":
		if private {
			k, err = x509.ParsePKCS1PrivateKey(der)
		} else {
			k, err = x509.ParsePKCS1PublicKey(der)
		}
	case "cert":
		var c *x509.Certificate
		if c, err = x509.ParseCertificate(der); err == nil {
			k = c.PublicKey
		}
	default:
		k, err = x509.ParsePKIXPublicKey(der)
	}
	if err != nil {
		return nil, cryptoError{"ERR_OSSL_UNSUPPORTED", "Failed to read the key: " + strings.TrimPrefix(err.Error(), "x509: ")}
	}
	return &cryptoKey{k}, nil
}

func keyCurve(name string) (elliptic.Curve, string, error) {
	switch strings.ToLower(name) {
	case "p-256", "prime256v1", "secp256r1":
		return elliptic.P256(), "P-256", nil
	case "p-384", "secp384r1":
		return elliptic.P384(), "P-384", nil
	case "p-521", "secp521r1":
		return elliptic.P521(), "P-521", nil
	case "p-224", "secp224r1":
		return elliptic.P224(), "P-224", nil
	}
	return nil, "", cryptoError{"ERR_CRYPTO_INVALID_CURVE", "Invalid EC curve name: " + name}
}

func ecdhCurve(name string) (ecdh.Curve, error) {
	switch strings.ToLower(name) {
	case "x25519":
		return ecdh.X25519(), nil
	case "p-256", "prime256v1", "secp256r1":
		return ecdh.P256(), nil
	case "p-384", "secp384r1":
		return ecdh.P384(), nil
	case "p-521", "secp521r1":
		return ecdh.P521(), nil
	}
	return nil, cryptoError{"ERR_CRYPTO_INVALID_CURVE", "Invalid EC curve name: " + name}
}

func keyFromRaw(kind string, data []byte, private bool) (*cryptoKey, error) {
	bad := cryptoError{"ERR_CRYPTO_INVALID_KEYLEN", "Invalid key length"}
	switch strings.ToLower(kind) {
	case "secret":
		return &cryptoKey{bytes.Clone(data)}, nil
	case "ed25519":
		if private && len(data) == ed25519.SeedSize {
			return &cryptoKey{ed25519.NewKeyFromSeed(data)}, nil
		}
		if private || len(data) != ed25519.PublicKeySize {
			return nil, bad
		}
		return &cryptoKey{ed25519.PublicKey(bytes.Clone(data))}, nil
	case "x25519":
		var k any
		var err error
		if private {
			k, err = ecdh.X25519().NewPrivateKey(data)
		} else {
			k, err = ecdh.X25519().NewPublicKey(data)
		}
		if err != nil {
			return nil, bad
		}
		return &cryptoKey{k}, nil
	}
	curve, _, err := keyCurve(kind)
	if err != nil {
		return nil, err
	}
	if private {
		k, err := ecdsa.ParseRawPrivateKey(curve, data)
		if err != nil {
			return nil, bad
		}
		return &cryptoKey{k}, nil
	}
	if len(data) > 0 && (data[0] == 2 || data[0] == 3) { // a compressed point
		x, y := elliptic.UnmarshalCompressed(curve, data)
		if x == nil {
			return nil, bad
		}
		n := (curve.Params().BitSize + 7) / 8
		data = append([]byte{4}, append(x.FillBytes(make([]byte, n)), y.FillBytes(make([]byte, n))...)...)
	}
	k, err := ecdsa.ParseUncompressedPublicKey(curve, data)
	if err != nil {
		return nil, bad
	}
	return &cryptoKey{k}, nil
}

// jwk is a JSON Web Key's key material (RFC 7518, 8037), base64url.
type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	D   string `json:"d,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	P   string `json:"p,omitempty"`
	Q   string `json:"q,omitempty"`
	DP  string `json:"dp,omitempty"`
	DQ  string `json:"dq,omitempty"`
	QI  string `json:"qi,omitempty"`
	K   string `json:"k,omitempty"`
}

func keyFromJWK(data []byte) (*cryptoKey, error) {
	bad := cryptoError{"ERR_CRYPTO_INVALID_JWK", "Invalid JWK data"}
	var j jwk
	if json.Unmarshal(data, &j) != nil {
		return nil, bad
	}
	failed := false
	get := func(s string) []byte {
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
		failed = failed || err != nil || len(b) == 0
		return b
	}
	num := func(s string) *big.Int { return new(big.Int).SetBytes(get(s)) }
	switch j.Kty {
	case "oct":
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(j.K, "="))
		if err != nil {
			return nil, bad
		}
		return &cryptoKey{b}, nil
	case "RSA":
		e := num(j.E)
		if failed || !e.IsInt64() || e.Int64() > 1<<31-1 || e.Int64() < 2 {
			return nil, bad
		}
		pub := rsa.PublicKey{N: num(j.N), E: int(e.Int64())}
		if j.D == "" {
			if failed {
				return nil, bad
			}
			return &cryptoKey{&pub}, nil
		}
		k := &rsa.PrivateKey{PublicKey: pub, D: num(j.D), Primes: []*big.Int{num(j.P), num(j.Q)}}
		if failed || k.Validate() != nil {
			return nil, bad
		}
		k.Precompute()
		return &cryptoKey{k}, nil
	case "EC":
		c, _, err := keyCurve(j.Crv)
		if err != nil {
			return nil, err
		}
		n := (c.Params().BitSize + 7) / 8
		x, y := get(j.X), get(j.Y)
		if failed || len(x) != n || len(y) != n {
			return nil, bad
		}
		pub, err := keyFromRaw(j.Crv, slices.Concat([]byte{4}, x, y), false)
		if err != nil || j.D == "" {
			if err != nil {
				err = bad
			}
			return pub, err
		}
		k, err := keyFromRaw(j.Crv, get(j.D), true)
		if err != nil || failed || !k.key.(*ecdsa.PrivateKey).PublicKey.Equal(pub.key) {
			return nil, bad
		}
		return k, nil
	case "OKP":
		if j.Crv != "Ed25519" && j.Crv != "X25519" {
			return nil, unsupported("Unsupported JWK curve %q", j.Crv)
		}
		pub, err := keyFromRaw(j.Crv, get(j.X), false)
		if err != nil || failed {
			return nil, bad
		}
		if j.D == "" {
			return pub, nil
		}
		k, err := keyFromRaw(j.Crv, get(j.D), true)
		if err != nil || failed {
			return nil, bad
		}
		if mine, _ := k.public(); !samePublic(mine, pub.key) {
			return nil, bad
		}
		return k, nil
	}
	return nil, unsupported("Unsupported JWK key type %q", j.Kty)
}

func samePublic(a, b any) bool {
	k, ok := a.(interface{ Equal(crypto.PublicKey) bool })
	return ok && k.Equal(b)
}

func (k *cryptoKey) jwk() (*jwk, error) {
	enc := base64.RawURLEncoding.EncodeToString
	num := func(n *big.Int) string { return enc(n.Bytes()) }
	switch v := k.key.(type) {
	case []byte:
		return &jwk{Kty: "oct", K: enc(v)}, nil
	case *rsa.PublicKey:
		return &jwk{Kty: "RSA", N: num(v.N), E: num(big.NewInt(int64(v.E)))}, nil
	case *rsa.PrivateKey:
		if len(v.Primes) != 2 {
			return nil, unsupported("RSA keys of more than two primes have no JWK here")
		}
		v.Precompute()
		return &jwk{Kty: "RSA", N: num(v.N), E: num(big.NewInt(int64(v.E))), D: num(v.D), P: num(v.Primes[0]), Q: num(v.Primes[1]),
			DP: num(v.Precomputed.Dp), DQ: num(v.Precomputed.Dq), QI: num(v.Precomputed.Qinv)}, nil
	case *ecdsa.PublicKey:
		b, err := v.Bytes()
		if err != nil {
			return nil, err
		}
		n := len(b) / 2
		return &jwk{Kty: "EC", Crv: v.Params().Name, X: enc(b[1 : 1+n]), Y: enc(b[1+n:])}, nil
	case *ecdsa.PrivateKey:
		j, err := (&cryptoKey{&v.PublicKey}).jwk()
		if err != nil {
			return nil, err
		}
		b, err := v.Bytes()
		j.D = enc(b)
		return j, err
	case ed25519.PublicKey:
		return &jwk{Kty: "OKP", Crv: "Ed25519", X: enc(v)}, nil
	case ed25519.PrivateKey:
		return &jwk{Kty: "OKP", Crv: "Ed25519", X: enc(v.Public().(ed25519.PublicKey)), D: enc(v.Seed())}, nil
	case *ecdh.PublicKey:
		return &jwk{Kty: "OKP", Crv: "X25519", X: enc(v.Bytes())}, nil
	case *ecdh.PrivateKey:
		return &jwk{Kty: "OKP", Crv: "X25519", X: enc(v.PublicKey().Bytes()), D: enc(v.Bytes())}, nil
	}
	return nil, errWrongKey
}

// keyWrite is the other way round; a cipher name (aes-256-cbc) and a passphrase encrypt a PKCS #8 key.
func (k *cryptoKey) write(format, kind, cipherName string, passphrase []byte) ([]byte, error) {
	switch format {
	case "jwk":
		j, err := k.jwk()
		if err != nil {
			return nil, err
		}
		return json.Marshal(j)
	case "raw":
		switch v := k.key.(type) {
		case []byte:
			return v, nil
		case *ecdsa.PublicKey:
			return v.Bytes()
		case *ecdsa.PrivateKey:
			return v.Bytes()
		case ed25519.PublicKey:
			return v, nil
		case ed25519.PrivateKey:
			return v.Seed(), nil
		case *ecdh.PublicKey:
			return v.Bytes(), nil
		case *ecdh.PrivateKey:
			return v.Bytes(), nil
		}
		return nil, errWrongKey
	}
	var der []byte
	var err error
	name := ""
	switch kind {
	case "spki":
		name = "PUBLIC KEY"
		der, err = x509.MarshalPKIXPublicKey(k.key)
	case "pkcs8":
		name = "PRIVATE KEY"
		if der, err = x509.MarshalPKCS8PrivateKey(k.key); err == nil && cipherName != "" {
			name = "ENCRYPTED PRIVATE KEY"
			der, err = encryptPKCS8(der, cipherName, passphrase)
		}
	case "sec1":
		name = "EC PRIVATE KEY"
		v, ok := k.key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errWrongKey
		}
		der, err = x509.MarshalECPrivateKey(v)
	case "pkcs1":
		switch v := k.key.(type) {
		case *rsa.PublicKey:
			name, der = "RSA PUBLIC KEY", x509.MarshalPKCS1PublicKey(v)
		case *rsa.PrivateKey:
			name, der = "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(v)
		default:
			return nil, errWrongKey
		}
	default:
		return nil, unsupported("Unknown key type %q", kind)
	}
	if err != nil || format == "der" {
		return der, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: name, Bytes: der}), nil
}

// ---- encrypted PKCS #8 (PBES2: PBKDF2 and AES-CBC) ----

var (
	errNoPassphrase = cryptoError{"ERR_MISSING_PASSPHRASE", "Passphrase required for encrypted key"}
	errBadDecrypt   = cryptoError{"ERR_OSSL_BAD_DECRYPT", "Failed to decrypt the key: is the passphrase right?"}

	oidPBES2  = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 13}
	oidPBKDF2 = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 12}
	oidPRFs   = map[string]crypto.Hash{"1.2.840.113549.2.7": crypto.SHA1, "1.2.840.113549.2.9": crypto.SHA256, "1.2.840.113549.2.10": crypto.SHA384, "1.2.840.113549.2.11": crypto.SHA512}
	oidAES    = map[string]int{"2.16.840.1.101.3.4.1.2": 16, "2.16.840.1.101.3.4.1.22": 24, "2.16.840.1.101.3.4.1.42": 32}
)

type algorithmID struct {
	ID     asn1.ObjectIdentifier
	Params asn1.RawValue `asn1:"optional"`
}

type encryptedPKCS8 struct {
	Algorithm struct {
		ID     asn1.ObjectIdentifier
		Params struct{ KDF, Cipher algorithmID }
	}
	Data []byte
}

type pbkdf2Params struct {
	Salt   []byte
	Count  int
	Length int         `asn1:"optional"`
	PRF    algorithmID `asn1:"optional"`
}

func decryptPKCS8(der, passphrase []byte) ([]byte, error) {
	if passphrase == nil {
		return nil, errNoPassphrase
	}
	var e encryptedPKCS8
	var p pbkdf2Params
	var iv []byte
	if _, err := asn1.Unmarshal(der, &e); err != nil || !e.Algorithm.ID.Equal(oidPBES2) || !e.Algorithm.Params.KDF.ID.Equal(oidPBKDF2) {
		return nil, unsupported("Unsupported encryption of a private key: only PBKDF2 with AES-CBC is")
	}
	if _, err := asn1.Unmarshal(e.Algorithm.Params.KDF.Params.FullBytes, &p); err != nil {
		return nil, errBadDecrypt
	}
	h := crypto.SHA1
	if len(p.PRF.ID) > 0 {
		h = oidPRFs[p.PRF.ID.String()]
	}
	size := oidAES[e.Algorithm.Params.Cipher.ID.String()]
	if _, err := asn1.Unmarshal(e.Algorithm.Params.Cipher.Params.FullBytes, &iv); err != nil || h == 0 || size == 0 {
		return nil, unsupported("Unsupported encryption of a private key: only PBKDF2 with AES-CBC is")
	}
	if p.Count < 1 || p.Count > 10_000_000 {
		return nil, errBadDecrypt
	}
	key, err := pbkdf2Key(h, passphrase, p.Salt, p.Count, size)
	if err != nil {
		return nil, err
	}
	out, err := cipherOnce(fmt.Sprintf("aes-%d-cbc", size*8), key, iv, e.Data, false)
	if err != nil {
		return nil, errBadDecrypt
	}
	return out, nil
}

func encryptPKCS8(der []byte, name string, passphrase []byte) ([]byte, error) {
	if passphrase == nil {
		return nil, errNoPassphrase
	}
	size := map[string]int{"aes-128-cbc": 16, "aes-192-cbc": 24, "aes-256-cbc": 32, "aes128": 16, "aes192": 24, "aes256": 32}[strings.ToLower(name)]
	if size == 0 {
		return nil, unsupported("Private keys can be encrypted with aes-128-cbc, aes-192-cbc or aes-256-cbc, not %q", name)
	}
	salt, iv := make([]byte, 16), make([]byte, 16)
	_, _ = rand.Read(salt)
	_, _ = rand.Read(iv)
	key, err := pbkdf2Key(crypto.SHA256, passphrase, salt, 2048, size)
	if err != nil {
		return nil, err
	}
	data, err := cipherOnce(fmt.Sprintf("aes-%d-cbc", size*8), key, iv, der, true)
	if err != nil {
		return nil, err
	}
	raw := func(v any) asn1.RawValue {
		b, e := asn1.Marshal(v)
		err = errors.Join(err, e)
		return asn1.RawValue{FullBytes: b}
	}
	var e encryptedPKCS8
	e.Algorithm.ID = oidPBES2
	e.Algorithm.Params.KDF = algorithmID{oidPBKDF2, raw(pbkdf2Params{Salt: salt, Count: 2048,
		PRF: algorithmID{asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 9}, asn1.NullRawValue}})}
	e.Algorithm.Params.Cipher = algorithmID{asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, map[int]int{16: 2, 24: 22, 32: 42}[size]}, raw(iv)}
	e.Data = data
	if err != nil {
		return nil, err
	}
	return asn1.Marshal(e)
}

// ---- making keys ----

func keyGenerate(kind string, bits, exponent int, curve string) (*cryptoKey, error) {
	switch kind {
	case "rsa":
		if bits < 1024 || bits > 4096 {
			return nil, cryptoError{"ERR_OUT_OF_RANGE", "modulusLength must be from 1024 to 4096"}
		}
		if exponent != 65537 {
			return nil, unsupported("RSA keys are made with the public exponent 65537 only")
		}
		k, err := rsa.GenerateKey(rand.Reader, bits)
		return &cryptoKey{k}, err
	case "ec":
		c, _, err := keyCurve(curve)
		if err != nil {
			return nil, err
		}
		k, err := ecdsa.GenerateKey(c, rand.Reader)
		return &cryptoKey{k}, err
	case "ed25519":
		_, k, err := ed25519.GenerateKey(rand.Reader)
		return &cryptoKey{k}, err
	case "x25519":
		k, err := ecdh.X25519().GenerateKey(rand.Reader)
		return &cryptoKey{k}, err
	}
	return nil, cryptoError{"ERR_INVALID_ARG_VALUE", "Unknown or unsupported key type: " + kind}
}

// ---- signing ----

// keySign signs data: hash "" is the key's own way (Ed25519); padding is "", "pss" or "pkcs1"; salt is a length, or
// -1 for the digest's and -2 for the longest; p1363 gives an EC signature as r and s instead of DER.
func keySign(k *cryptoKey, hash string, data []byte, padding string, salt int, p1363 bool) ([]byte, error) {
	if v, ok := k.key.(ed25519.PrivateKey); ok {
		if hash != "" {
			return nil, cryptoError{"ERR_CRYPTO_UNSUPPORTED_OPERATION", "Unsupported crypto operation"}
		}
		return ed25519.Sign(v, data), nil
	}
	h, sum, err := digestOf(hash, data)
	if err != nil {
		return nil, err
	}
	switch v := k.key.(type) {
	case *rsa.PrivateKey:
		if padding == "pss" {
			o, err := pssOptions(salt)
			if err != nil {
				return nil, err
			}
			return rsa.SignPSS(rand.Reader, v, h, sum, o)
		}
		return rsa.SignPKCS1v15(nil, v, h, sum)
	case *ecdsa.PrivateKey:
		sig, err := ecdsa.SignASN1(rand.Reader, v, sum)
		if err != nil || !p1363 {
			return sig, err
		}
		var rs struct{ R, S *big.Int }
		if _, err := asn1.Unmarshal(sig, &rs); err != nil {
			return nil, err
		}
		n := (v.Params().BitSize + 7) / 8
		return append(rs.R.FillBytes(make([]byte, n)), rs.S.FillBytes(make([]byte, n))...), nil
	}
	return nil, errWrongKey
}

func keyVerify(k *cryptoKey, hash string, data []byte, padding string, salt int, p1363 bool, sig []byte) (bool, error) {
	pub, err := k.public()
	if err != nil {
		return false, err
	}
	if v, ok := pub.(ed25519.PublicKey); ok {
		if hash != "" {
			return false, cryptoError{"ERR_CRYPTO_UNSUPPORTED_OPERATION", "Unsupported crypto operation"}
		}
		return ed25519.Verify(v, data, sig), nil
	}
	h, sum, err := digestOf(hash, data)
	if err != nil {
		return false, err
	}
	switch v := pub.(type) {
	case *rsa.PublicKey:
		if padding == "pss" {
			o, err := pssOptions(salt)
			if err != nil {
				return false, err
			}
			return rsa.VerifyPSS(v, h, sum, sig, o) == nil, nil
		}
		return rsa.VerifyPKCS1v15(v, h, sum, sig) == nil, nil
	case *ecdsa.PublicKey:
		if p1363 {
			n := (v.Params().BitSize + 7) / 8
			if len(sig) != 2*n {
				return false, nil
			}
			sig, err = asn1.Marshal(struct{ R, S *big.Int }{new(big.Int).SetBytes(sig[:n]), new(big.Int).SetBytes(sig[n:])})
			if err != nil {
				return false, err
			}
		}
		return ecdsa.VerifyASN1(v, sum, sig), nil
	}
	return false, errWrongKey
}

func digestOf(name string, data []byte) (crypto.Hash, []byte, error) {
	if name == "" {
		name = "sha256"
	}
	h, err := cryptoHash(name)
	if err != nil {
		return 0, nil, err
	}
	s := h.New()
	_, _ = s.Write(data)
	return h, s.Sum(nil), nil
}

// pssOptions: Go has no way to ask for no salt.
func pssOptions(salt int) (*rsa.PSSOptions, error) {
	switch {
	case salt == -1:
		salt = rsa.PSSSaltLengthEqualsHash
	case salt == -2:
		salt = rsa.PSSSaltLengthAuto
	case salt <= 0:
		return nil, unsupported("An RSA-PSS salt length of %d isn't supported", salt)
	}
	return &rsa.PSSOptions{SaltLength: salt}, nil
}

// ---- RSA encryption and key agreement ----

// rsaCrypt: op is publicEncrypt, privateDecrypt, privateEncrypt or publicDecrypt; padding is oaep or pkcs1.
func rsaCrypt(op string, k *cryptoKey, padding, hash string, label, data []byte) ([]byte, error) {
	bad := cryptoError{"ERR_OSSL_RSA_OAEP_DECODING_ERROR", "RSA operation failed: wrong key, or damaged or too long data"}
	pub, err := k.public()
	if err != nil {
		return nil, err
	}
	rpub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errWrongKey
	}
	rpriv, _ := k.key.(*rsa.PrivateKey)
	if rpriv == nil && strings.HasPrefix(op, "private") {
		return nil, errWrongKey
	}
	h := crypto.SHA1
	if hash != "" {
		if h, err = cryptoHash(hash); err != nil {
			return nil, err
		}
	}
	var out []byte
	switch {
	case op == "publicEncrypt" && padding == "oaep":
		out, err = rsa.EncryptOAEP(h.New(), rand.Reader, rpub, data, label)
	case op == "publicEncrypt":
		out, err = rsa.EncryptPKCS1v15(rand.Reader, rpub, data) //nolint:staticcheck // Node has it
	case op == "privateDecrypt" && padding == "oaep":
		out, err = rsa.DecryptOAEP(h.New(), nil, rpriv, data, label)
	case op == "privateDecrypt":
		out, err = rsa.DecryptPKCS1v15(nil, rpriv, data) //nolint:staticcheck
	case op == "privateEncrypt" && padding == "pkcs1": // a signature over the data as it is
		out, err = rsa.SignPKCS1v15(nil, rpriv, 0, data)
	case op == "publicDecrypt" && padding == "pkcs1":
		n := rpub.Size()
		c := new(big.Int).SetBytes(data)
		if len(data) != n || c.Cmp(rpub.N) >= 0 {
			return nil, bad
		}
		m := new(big.Int).Exp(c, big.NewInt(int64(rpub.E)), rpub.N).FillBytes(make([]byte, n))
		i := 2
		for i < n && m[i] == 0xff {
			i++
		}
		if m[0] != 0 || m[1] != 1 || i < 10 || i >= n || m[i] != 0 {
			return nil, bad
		}
		out = m[i+1:]
	default:
		return nil, unsupported("%s doesn't support this padding", op)
	}
	if err != nil {
		return nil, bad
	}
	return out, nil
}

// keyAgree is ECDH, on a NIST curve or X25519.
func keyAgree(private, public *cryptoKey) ([]byte, error) {
	bad := cryptoError{"ERR_CRYPTO_INCOMPATIBLE_KEY", "Incompatible keys for Diffie-Hellman"}
	var a *ecdh.PrivateKey
	var b *ecdh.PublicKey
	var err error
	switch v := private.key.(type) {
	case *ecdh.PrivateKey:
		a = v
	case *ecdsa.PrivateKey:
		a, err = v.ECDH()
	default:
		return nil, errWrongKey
	}
	pub, err2 := public.public()
	if err = errors.Join(err, err2); err != nil {
		return nil, bad
	}
	switch v := pub.(type) {
	case *ecdh.PublicKey:
		b = v
	case *ecdsa.PublicKey:
		b, err = v.ECDH()
	default:
		return nil, bad
	}
	if err != nil || a.Curve() != b.Curve() {
		return nil, bad
	}
	out, err := a.ECDH(b)
	if err != nil {
		return nil, bad
	}
	return out, nil
}

// ---- for JS ----

func (c *call) cryptoKey(i int) (*cryptoKey, error) {
	if v, ok := c.goValue(i); ok {
		if k, ok := v.Interface().(*cryptoKey); ok {
			return k, nil
		}
	}
	return nil, errWrongKey
}

// keyGenerateAsync makes a key pair; off the loop, one at a time for the app, since it can take seconds.
func (vm *VM) keyGenerateAsync() any {
	return func(ctx context.Context, kind string, bits, exponent int, curve string) (*cryptoResult, error) {
		if err := vm.slowTurn(ctx); err != nil {
			return nil, err
		}
		defer func() { <-vm.slow }()
		k, err := keyGenerate(kind, bits, exponent, curve)
		if err != nil {
			return cryptoFail(err), nil
		}
		pub, err := k.public()
		return &cryptoResult{Key: k, Public: &cryptoKey{pub}}, err
	}
}

func init() {
	ret := func(b []byte, err error) *cryptoResult {
		if err != nil {
			return cryptoFail(err)
		}
		return &cryptoResult{Data: b}
	}
	key := func(k *cryptoKey, err error) *cryptoResult {
		if err != nil {
			return cryptoFail(err)
		}
		return &cryptoResult{Key: k}
	}
	stdFuncs["keyRead"] = func(format, kind string, data, passphrase []byte, private bool) *cryptoResult {
		return key(keyRead(format, kind, data, passphrase, private))
	}
	stdFuncs["keyWrite"] = func(k *cryptoKey, format, kind, cipher string, passphrase []byte) *cryptoResult {
		return ret(k.write(format, kind, cipher, passphrase))
	}
	stdFuncs["keyPublic"] = func(k *cryptoKey) *cryptoResult {
		pub, err := k.public()
		return key(&cryptoKey{pub}, err)
	}
	stdFuncs["keySign"] = func(_ context.Context, k *cryptoKey, hash string, data []byte, padding string, salt int, p1363 bool) *cryptoResult {
		return ret(keySign(k, hash, data, padding, salt, p1363))
	}
	stdFuncs["keyVerify"] = func(_ context.Context, k *cryptoKey, hash string, data []byte, padding string, salt int, p1363 bool, sig []byte) *cryptoResult {
		ok, err := keyVerify(k, hash, data, padding, salt, p1363, sig)
		if err != nil {
			return cryptoFail(err)
		}
		return &cryptoResult{OK: ok}
	}
	stdFuncs["rsaCrypt"] = func(op string, k *cryptoKey, padding, hash string, label, data []byte) *cryptoResult {
		return ret(rsaCrypt(op, k, padding, hash, label, data))
	}
	stdFuncs["keyAgree"] = func(private, public *cryptoKey) *cryptoResult { return ret(keyAgree(private, public)) }
	// keyInfo: what a key is: [secret | public | private, type, bits or bytes, curve, exponent]
	stdNatives["keyInfo"] = func(c *call) (any, error) {
		k, err := c.cryptoKey(0)
		if err != nil {
			return nil, err
		}
		if b, ok := k.key.([]byte); ok {
			return c.vm.jsPlain([]any{"secret", "", len(b), "", 0})
		}
		kind := "public"
		if k.private() {
			kind = "private"
		}
		pub, err := k.public()
		if err != nil {
			return nil, err
		}
		switch v := pub.(type) {
		case *rsa.PublicKey:
			return c.vm.jsPlain([]any{kind, "rsa", v.N.BitLen(), "", v.E})
		case *ecdsa.PublicKey:
			return c.vm.jsPlain([]any{kind, "ec", v.Params().BitSize, v.Params().Name, 0})
		case ed25519.PublicKey:
			return c.vm.jsPlain([]any{kind, "ed25519", 256, "", 0})
		}
		return c.vm.jsPlain([]any{kind, "x25519", 256, "", 0})
	}
	stdNatives["keyEqual"] = func(c *call) (any, error) {
		a, err := c.cryptoKey(0)
		if err != nil {
			return nil, err
		}
		b, err := c.cryptoKey(1)
		if err != nil {
			return nil, err
		}
		if x, ok := a.key.([]byte); ok {
			y, ok := b.key.([]byte)
			return ok && subtle.ConstantTimeCompare(x, y) == 1, nil
		}
		if a.private() != b.private() {
			return false, nil
		}
		if a.private() {
			k, ok := a.key.(interface{ Equal(crypto.PrivateKey) bool })
			return ok && k.Equal(b.key), nil
		}
		return samePublic(a.key, b.key), nil
	}
}
