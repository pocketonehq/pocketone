// The calls of a collection's API, in the order they're listed, and their addresses.
import * as accounts from './accounts'
import type { Answer, Collection } from './example'
import * as records from './records'
import type { Params } from './table'

export type About = { ctx: pages.Context; c: Collection; name: string; url: string }
export type Endpoint = { title?: string; method: string; path: string; needs?: string; params?: Params[]; more?: any; answers?: Answer[] }
/** What a page says about a call. code is in the order of languages. */
export type Call = { about: any; who: { text: string; rule?: string }[]; code: [string, string, string]; endpoints: Endpoint[] }
type Listed = { slug: string; label: string; off?: string; about: (a: About) => Call }

export const languages = [
  { slug: 'js', label: 'JavaScript', docs: 'https://ganigeorgiev.com/pocketbase/js-sdk' },
  { slug: 'dart', label: 'Dart', docs: 'https://ganigeorgiev.com/pocketbase/dart-sdk' },
  { slug: 'curl', label: 'curl', docs: '' },
]

/** A page's address. code is the language someone chose, which stays chosen. */
export const at = (name: string, call = '', code = '') =>
  ['/_/api-preview', ...[name, call].filter(Boolean).map(encodeURIComponent)].join('/') + (name ? '' : '/') + (code && `?code=${encodeURIComponent(code)}`)

/** The collection in the address, by name or id, with everything in it. */
export function collection(ctx: pages.Context): Collection {
  try {
    return ctx.pb().collections.getOne(ctx.params.name)
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}

export function groups(c: Collection): { heading: string; calls: Listed[] }[] {
  const call = (slug: string, label: string, about: Listed['about'], on = true): Listed => ({ slug, label, about, off: on ? undefined : `Not turned on for ${c.name}` })
  const out = [{
    heading: 'Records',
    calls: [
      call('list', 'List and search', records.list),
      call('view', 'View', records.view),
      ...(c.type === 'view' ? [] : [
        call('create', 'Create', records.create),
        call('update', 'Update', records.update),
        call('delete', 'Delete', records.remove),
        call('realtime', 'Realtime', records.realtime),
        call('batch', 'Batch', records.batch),
      ]),
    ],
  }]
  if (c.type !== 'auth') return out
  const password = c.passwordAuth.enabled
  const superusers = c.name === '_superusers' // no OAuth2, always verified, and they change their email directly
  return [...out, {
    heading: 'Accounts',
    calls: [
      call('auth-methods', 'Sign-in methods', accounts.methods),
      call('auth-with-password', 'Sign in with a password', accounts.password, password),
      ...(superusers ? [] : [call('auth-with-oauth2', 'Sign in with OAuth2', accounts.oauth2, c.oauth2.enabled)]),
      call('auth-with-otp', 'Sign in with a one-time code (OTP)', accounts.otp, c.otp.enabled),
      call('auth-refresh', 'Refresh a token', accounts.refresh),
      ...(superusers ? [] : [call('verification', 'Verify an email', accounts.verification)]),
      call('password-reset', 'Reset a password', accounts.passwordReset, password),
      ...(superusers ? [] : [call('email-change', 'Change an email', accounts.emailChange)]),
      call('impersonate', 'Impersonate', accounts.impersonate),
    ],
  }]
}
