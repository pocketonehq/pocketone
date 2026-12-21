---
title: Authentication Plugin
description: The built-in auth plugin keeps PocketBase auth in a cookie and adds ctx.session sign-in methods.
---

# Authentication Plugin

The `auth` plugin gives you cookie sessions on PocketBase auth. Its sign-in methods call PocketBase's own auth API
in-process (no network), so MFA, the auth rate limits, new-device alerts and your `onRecordAuth*Request` hooks apply
as they do for any PocketBase client. The plugin keeps the token PocketBase returns in a cookie.

```ts
// pb_pages/+config.ts
module.exports = {
  plugins: ['auth'],
}
```

## What it does on every request

It reads the `pb_auth` cookie, validates the token and sets `ctx.auth` to the authenticated record. A bad cookie is cleared.

`ctx.auth` is also set without the plugin when a request carries PocketBase's own `Authorization` header.

## `ctx.session`

| Method | |
|---|---|
| `register(email, password, { collection = 'users', data, verify = true, signIn = true }?)` | Create an auth record through PocketBase's create-record API, as a guest, so the collection's create rule applies. `data` holds extra fields. `verify` sends the verification email; `signIn` signs the new account in with the password (returns `{ token: '', record }` when `false`). |
| `signInWithPassword(identity, password, { collection, identityField, mfaId }?)` | Sign in with a password. `identity` is any of the collection's identity fields (email by default). |
| `requestOTP(email, { collection, create = false }?)` | Send a one-time password. Returns the `otpId`. An unknown email still gets an id, one that never validates; with `create: true` the account is created first. |
| `signInWithOTP(otpId, code, { collection, mfaId }?)` | Sign in with a one-time password. |
| `signInAnonymously({ collection }?)` | Sign in as a new anonymous user. Refused where the collection's MFA applies to the account, since it has no second method. |
| `requestOAuth2(provider, { collection, redirectPath = '/auth/oauth/confirm', redirect = true }?)` | Store state in a cookie and return the provider's URL. With `redirect` it also sends the redirect; pass `redirect: false` to send the URL some other way. `redirectPath` must be a path on this site. |
| `signInWithOAuth2(state, code, { createData, mfaId }?)` | Complete an OAuth2 sign-in on the redirect path. Returns `{ token, record, meta }`; `meta.isNew` is `true` for a new account. |
| `signIn(record)` | Set the cookie for a record you authenticated yourself. It makes none of PocketBase's sign-in checks, MFA included. |
| `signOut()` | Sign out. |
| `authMethods({ collection }?)` | The sign-in methods a collection has turned on: `{ password: { enabled, identityFields }, otp: { enabled }, mfa: { enabled }, oauth2: { enabled, providers: [{ name, displayName }] } }`, as PocketBase's auth-methods API. |

Every sign-in method sets `ctx.auth` for the rest of the request and returns `{ token, record }`.

A refused sign-in throws an error that carries PocketBase's answer, as the JS SDK's `ClientResponseError` does:
`e.message`, `e.status` and `e.response` (PocketBase's JSON body; `e.data` is the same object).

### MFA

With MFA turned on (Collections → `users` → Options → Multi-factor authentication) and the collection's MFA rule
matching the account (an empty rule matches every account), signing in takes two different methods, as in PocketBase.
The first one throws an error whose `e.response.mfaId` is set, and signs no one in. The second one, with another
method, finishes the sign-in.

Pages remembers the pending `mfaId` in the `pb_mfa` cookie for the collection's MFA duration, so the second call
doesn't have to pass it. Pass `{ mfaId }` yourself to use a different one. Signing in or out clears the cookie.

```ts
// a password, then a one-time code by email
try {
  ctx.session.signInWithPassword(identity, password)
} catch (e) {
  if (!e.response?.mfaId) throw e
  const otpId = ctx.session.requestOTP(identity) // show the code form with this otpId
}

// on the code form's post
ctx.session.signInWithOTP(otpId, code) // signed in
```

The same method twice doesn't count: a second password sign-in starts over with a new `mfaId`. The
[auth starter](/docs/starters/auth) does password, then an emailed code.

### Email flows

These use PocketBase's own checks and mail templates. The request methods never reveal whether an email exists.

| Method | |
|---|---|
| `requestVerification(email, { collection }?)` | Send the verification email (skipped for an account that's already verified). |
| `confirmVerification(token)` | Mark the account verified. Returns the record. |
| `requestPasswordReset(email, { collection }?)` | Send the password reset email. |
| `confirmPasswordReset(token, password, passwordConfirm)` | Set the new password (and mark the account verified). Returns the record. |
| `requestEmailChange(newEmail)` | Send a confirmation email to `newEmail`. Needs a signed-in user (`ctx.auth`). |
| `confirmEmailChange(token, password)` | Change the email after checking the current password. Returns the record. |

A bad or expired token throws an error.

## Example

```ts
// pb_pages/login.ts
module.exports = {
  post(ctx) {
    const { email, password } = ctx.req.body()
    try {
      ctx.session.signInWithPassword(email, password)
    } catch (e) {
      return { error: 'Invalid email or password', email }
    }
    return ctx.res.redirect('/')
  },
}
```

```ts
// pb_pages/logout.ts
module.exports = {
  post(ctx) {
    ctx.session.signOut()
    return ctx.res.redirect('/')
  },
}
```

See the [Authentication guide](../authentication.md) for complete flows: registration, one-time passwords, OAuth2 and anonymous sign-in.
