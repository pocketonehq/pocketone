---
title: Cryptography
description: Hash, sign, verify and encrypt in PocketOne with Node's crypto module or crypto.subtle, with examples for webhooks, signed links and stored secrets.
---

# Cryptography

Node's `crypto` module and the web's `crypto.subtle` are both here. The examples use Node's, which is shorter for most
jobs.

PocketBase already hashes the passwords of auth collections and signs their tokens. You need this page for the rest:
webhooks, links that expire, secrets you store, and other services' signatures.

## Check a webhook's signature

Services that call your app, such as Stripe or GitHub, sign what they send with a secret you both know. This checks
GitHub's:

```ts
// pb_hooks/github.pb.ts
import { createHmac, timingSafeEqual } from "node:crypto"

routerAdd("POST", "/webhooks/github", (e) => {
  const body = toString(e.request.body) // the text as it was sent
  const want = Buffer.from("sha256=" + createHmac("sha256", process.env.GITHUB_SECRET!).update(body).digest("hex"))
  const got = Buffer.from(e.request.header.get("X-Hub-Signature-256"))
  if (got.length !== want.length || !timingSafeEqual(got, want)) return e.json(401, { error: "wrong signature" })

  const event = JSON.parse(body)
  return e.json(200, { action: event.action })
})
```

Sign the text as it arrived. Parsing it and turning it back into JSON can change the spacing, and then the signature
doesn't match. `timingSafeEqual` compares without revealing, through how long it takes, how much of a guess was right.

## Make a link that expires

Sign the link's parts with a secret, and nobody can change them. This gives a link that works for ten minutes:

```ts
// pb_hooks/links.pb.ts
import { createHmac, timingSafeEqual } from "node:crypto"

const secret = process.env.LINK_SECRET || "change me"
const sign = (id: string, until: string) => createHmac("sha256", secret).update(`${id}:${until}`).digest("base64url")

routerAdd("GET", "/share/{id}", (e) => {
  const id = e.request.pathValue("id")
  const until = String(Date.now() + 10 * 60 * 1000)
  return e.string(200, `/open/${id}?until=${until}&sig=${sign(id, until)}`)
}, $apis.requireAuth())

routerAdd("GET", "/open/{id}", (e) => {
  const query = e.request.url.query()
  const until = query.get("until")
  const got = Buffer.from(query.get("sig")), want = Buffer.from(sign(e.request.pathValue("id"), until))
  const valid = got.length === want.length && timingSafeEqual(got, want) && Date.now() < Number(until)
  return valid ? e.string(200, "here it is") : e.json(403, { error: "this link doesn't work any more" })
})
```

```bash
curl "http://127.0.0.1:8090/open/42?until=9999999999999&sig=guess"
# {"error":"this link doesn't work any more"}
```

## Make a random token

```ts
import { randomBytes, randomInt } from "node:crypto"

const token = randomBytes(32).toString("base64url") // for a link or an API key
const code = String(randomInt(0, 1_000_000)).padStart(6, "0") // a six-digit code
const id = crypto.randomUUID()
```

`Math.random()` can be guessed, so never use it for these. When you store a token, store its SHA-256 hash and compare
hashes: someone who reads your database then can't use the tokens.

## Encrypt what you store

AES-256-GCM keeps text secret and notices when someone changed it. This is for something your app has to read again,
such as another service's API key:

```ts
// pb_hooks/lib/secret-box.ts
import { createCipheriv, createDecipheriv, randomBytes } from "node:crypto"

// 32 bytes, from: openssl rand -base64 32
const key = () => Buffer.from(process.env.BOX_KEY!, "base64")

export function seal(text: string): string {
  const iv = randomBytes(12) // a new one each time
  const c = createCipheriv("aes-256-gcm", key(), iv)
  const data = Buffer.concat([c.update(text, "utf8"), c.final()])
  return Buffer.concat([iv, c.getAuthTag(), data]).toString("base64")
}

export function open(sealed: string): string {
  const b = Buffer.from(sealed, "base64")
  const d = createDecipheriv("aes-256-gcm", key(), b.subarray(0, 12))
  d.setAuthTag(b.subarray(12, 28))
  return Buffer.concat([d.update(b.subarray(28)), d.final()]).toString("utf8") // throws if it was changed
}
```

```ts
// pb_hooks/box.pb.ts
import { open, seal } from "./lib/secret-box"

routerAdd("GET", "/box", (e) => {
  const sealed = seal("sk-12345")
  return e.json(200, { hidden: !sealed.includes("12345"), opened: open(sealed) })
})
```

```bash
curl http://127.0.0.1:8090/box
# {"hidden":true,"opened":"sk-12345"}
```

Keep the key outside the database, in an environment variable. If you lose it, the data can't be read.

## Sign with a key pair

With a key pair, the private key signs and anyone with the public key can check. Ed25519 is a good default:

```ts
// pb_hooks/sign.pb.ts
import { generateKeyPairSync, sign, verify } from "node:crypto"

const { privateKey, publicKey } = generateKeyPairSync("ed25519")

routerAdd("GET", "/signed", (e) => {
  const message = Buffer.from("ship it")
  const signature = sign(null, message, privateKey)
  return e.json(200, {
    valid: verify(null, message, publicKey, signature),
    changed: verify(null, Buffer.from("ship it now"), publicKey, signature),
  })
})
```

```bash
curl http://127.0.0.1:8090/signed
# {"valid":true,"changed":false}
```

`createPrivateKey` and `createPublicKey` read keys you already have, as PEM text or JWK. For JWTs, use the `jose` or
`jsonwebtoken` package.

## Hash a password yourself

Use an auth collection when you can. For anything else a person types and you only have to check, such as a page's
password, use `scrypt`, which is slow on purpose:

```ts
// pb_hooks/gate.pb.ts
import { randomBytes, scrypt as scryptCallback, timingSafeEqual } from "node:crypto"
import { promisify } from "node:util"

const scrypt = promisify(scryptCallback) as (p: string, salt: Buffer, size: number) => Promise<Buffer>

const hash = async (password: string) => {
  const salt = randomBytes(16)
  return `${salt.toString("hex")}:${(await scrypt(password, salt, 32)).toString("hex")}`
}
const check = async (password: string, stored: string) => {
  const [salt, want] = stored.split(":").map((s) => Buffer.from(s, "hex"))
  return timingSafeEqual(await scrypt(password, salt, 32), want)
}

routerAdd("GET", "/gate", async (e) => {
  const stored = await hash("open sesame")
  return e.json(200, { right: await check("open sesame", stored), wrong: await check("let me in", stored) })
})
```

```bash
curl http://127.0.0.1:8090/gate
# {"right":true,"wrong":false}
```

Use the versions with a callback, as here: `scryptSync` and `pbkdf2Sync` hold up every other request while they work.

## crypto.subtle

The same jobs with the web's API, for code that also runs in a browser:

```ts
// pb_hooks/subtle.pb.ts
routerAdd("GET", "/subtle", async (e) => {
  const data = new TextEncoder().encode("hello")
  const digest = await crypto.subtle.digest("SHA-256", data)
  return e.string(200, Buffer.from(digest).toString("hex"))
})
```

```bash
curl http://127.0.0.1:8090/subtle
# 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
```

It has AES (CBC, CTR, GCM, KW), ChaCha20-Poly1305, HMAC, RSA, ECDSA, ECDH, Ed25519, X25519, PBKDF2 and HKDF.

## What's there

| | Algorithms |
|---|---|
| Hashes | MD5, SHA-1, SHA-2 and SHA-3 |
| Encryption | AES with 128, 192 or 256-bit keys (CBC, CTR, ECB, GCM), ChaCha20-Poly1305 |
| Signatures | HMAC, RSA, ECDSA, Ed25519 |
| Key agreement | ECDH, X25519 |
| Curves | P-224, P-256, P-384, P-521 |
| Keys from passwords | scrypt, PBKDF2, HKDF |

- RSA keys are 1024 to 4096 bits, with the usual exponent, 65537.
- The curve secp256k1 and classic Diffie-Hellman aren't there.
- One `scrypt` call may use as much memory as the app's [memory limit](index.md#6-memory-and-time-limits), if it has one, and go through 1 GB in all
  (`N * r * p * 128`); above that it throws. Calls with a callback run one at a time.
