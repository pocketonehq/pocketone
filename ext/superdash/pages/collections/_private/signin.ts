// What the Sign-in pages of an auth collection share. Each has a form for some of the collection's options, by their path in
// it (inputs.ts), and only what was changed is sent, so the rest stay as they are.
import { at, put } from 'appsettings'
import { meanwhile, print, refused } from 'api'
import { read, type Input } from 'inputs'
import { collection, crumbs, href } from './records'
import { full, others } from './schema'

export const superusers = '_superusers'

/** The auth collection of the address, as PocketBase's API has it. */
export function accounts(ctx: pages.Context) {
  const c = collection(ctx)
  if (!c.auth) throw ctx.httpError(404)
  return { c, coll: full(ctx, c) }
}

/** The pages above one of a collection's. */
export const above = (c: { name: string }) => crumbs([c.name, href(c)], ['Sign-in', href(c, 'sign-in')])

const empty: { [type: string]: any } = { bool: false, number: 0, lines: [] }
export const values = (from: any, fields: Input[]): any =>
  Object.fromEntries(fields.filter((f) => f.type !== 'heading').map((f) => [f.key, at(from, f.key) ?? empty[f.type] ?? '']))

type Options = {
  now: any // the values the form was drawn from
  typed?: (sent: any) => any // what fields doesn't have: the values of inputs the page draws itself
  own?: (path: string) => string // the key of the input an error is about, when it isn't the error's path
  coll: () => any // what errors no input shows are about
}

/** Reads the form and sends what changed: what send returned, or what to show again. */
export function save(ctx: pages.Context, fields: Input[], { now, typed, own = (path) => path, coll }: Options, send: (change: any, values: any) => any): { saved?: any; [data: string]: any } {
  const { values, errors } = read(ctx, fields, now)
  Object.assign(values, typed?.(ctx.req.event.request.postForm ?? {}))
  const again = (more: any) => {
    ctx.res.status(400)
    for (const f of fields) if (f.type === 'secret') values[f.key] = '' // never sent back to the page
    return { values, errors, was: print(now), more: [], ...more }
  }
  if (Object.keys(errors).length) return again({ problem: "This wasn't saved. Check the fields below." })
  if (ctx.req.event.request.postFormValue('was') !== print(now)) return again({ problem: meanwhile })
  const change: any = {}
  for (const key of Object.keys(values)) if (print(values[key]) !== print(now[key])) put(change, key, values[key])
  try {
    return { saved: send(change, values) }
  } catch (e) {
    const { problem, errors } = refused(e)
    const mine: any = {}, more: any = {}
    for (const [path, message] of Object.entries(errors)) (own(path) in values ? mine : more)[own(path)] = message
    return again({ problem, errors: mine, more: others(coll(), more) })
  }
}

// The emails PocketBase sends an account, by the name its test has for each.
const usual = ['{APP_NAME}', '{APP_URL}', '{RECORD:*}']
export const emails: { [name: string]: { label: string; path: string; placeholders: string[] } } = {
  verification: { label: 'Verification', path: 'verificationTemplate', placeholders: [...usual, '{TOKEN}'] },
  'password-reset': { label: 'Password reset', path: 'resetPasswordTemplate', placeholders: [...usual, '{TOKEN}'] },
  'email-change': { label: 'Confirm a new email address', path: 'confirmEmailChangeTemplate', placeholders: [...usual, '{TOKEN}'] },
  otp: { label: 'One-time password', path: 'otp.emailTemplate', placeholders: [...usual, '{OTP}', '{OTP_ID}'] },
  'login-alert': { label: 'Login alert', path: 'authAlert.emailTemplate', placeholders: [...usual, '{ALERT_INFO}'] },
}

const all: { [name: string]: { label: string; ends: string; users?: true } } = {
  authToken: { label: 'Sign-in', ends: 'Everyone signed in to this collection has to sign in again, in every app and on every device. Sign-in tokens made for its accounts stop working.' },
  verificationToken: { label: 'Email verification', ends: 'The links in verification emails already sent stop working.', users: true },
  passwordResetToken: { label: 'Password reset', ends: 'The links in password reset emails already sent stop working.' },
  emailChangeToken: { label: 'Email change', ends: 'The links in emails already sent to confirm a new address stop working.', users: true },
  fileToken: { label: 'Protected files', ends: 'Links to protected files stop working until the app asks for a new token.' },
}
/** The kinds of token of a collection. */
export const tokens = (c: { name: string }) => Object.fromEntries(Object.entries(all).filter(([, t]) => c.name !== superusers || !t.users))
