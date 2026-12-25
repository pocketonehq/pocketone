// How the accounts of a collection sign in: the methods here, and the providers, emails and tokens on pages of their own.
import { at } from 'appsettings'
import { print } from 'api'
import type { Input } from 'inputs'
import { crumbs, href } from '../_private/records'
import { indexOn, indexUnique, tabs } from '../_private/schema'
import { accounts, emails, save, superusers, values } from '../_private/signin'
import { known, logo } from '../_private/providers'

const identity = 'passwordAuth.identityFields'
const password: Input[] = [
  { key: '', label: 'Password', type: 'heading' },
  { key: 'passwordAuth.enabled', label: 'Sign in with a password', type: 'bool' },
]

// PocketBase takes a field that has a unique index of its own.
function identityFields(coll: any): string[] {
  const alone = coll.indexes.filter(indexUnique).map((sql: string) => /^\(\s*["'[]?(\w+)["'\]]?(?:\s+COLLATE\s+\w+)?(?:\s+(?:ASC|DESC))?\s*\)/i.exec(indexOn(sql))?.[1].toLowerCase())
  const can = coll.fields.filter((f: any) => f.name === 'email' || (!f.hidden && alone.includes(f.name.toLowerCase()))).map((f: any) => f.name)
  return [...new Set<string>([...coll.passwordAuth.identityFields, ...can])]
}

function mapped(coll: any): Input[] {
  const own = coll.fields.filter((f: any) => !['id', 'email', 'emailVisibility', 'verified', 'tokenKey', 'password'].includes(f.name))
  const into = (key: string, label: string, more: string[] = []): Input => ({
    key: 'oauth2.mappedFields.' + key, label, type: 'select', showIf: 'oauth2.enabled',
    options: [{ value: '', label: "Don't save it" }, ...own.filter((f: any) => ['text', 'editor', 'url', 'email', 'json', ...more].includes(f.type)).map((f: any) => ({ value: f.name }))],
  })
  return [into('name', "Save a new account's full name in"), into('avatarURL', 'Its picture in', ['file']), into('id', "Its id at the provider in"), into('username', 'Its username in')]
}

function methods(coll: any): Input[] {
  const isSuperusers = coll.name === superusers
  return [
    ...(isSuperusers ? [] : [
      { key: '', label: 'OAuth2', type: 'heading' },
      { key: 'oauth2.enabled', label: 'Sign in with the providers below', type: 'bool' },
      ...mapped(coll),
    ] as Input[]),
    { key: '', label: 'One-time password (OTP)', type: 'heading', help: isSuperusers ? 'Superusers can only have it together with multi-factor authentication, so turn both on or off.' : undefined },
    { key: 'otp.enabled', label: 'Sign in with a code sent by email', type: 'bool' },
    { key: 'otp.duration', label: 'Seconds a code works', type: 'number', min: 1, showIf: 'otp.enabled' },
    { key: 'otp.length', label: 'Digits in a code', type: 'number', min: 1, showIf: 'otp.enabled' },
    { key: '', label: 'Multi-factor authentication (MFA)', type: 'heading' },
    { key: 'mfa.enabled', label: 'Ask for two different methods', type: 'bool', help: 'An account signs in with any two of the methods that are on: password, one-time password or OAuth2.' },
    { key: 'mfa.duration', label: 'Seconds between the first and the second, at most', type: 'number', min: 1, showIf: 'mfa.enabled' },
    { key: 'mfa.rule', label: 'Only when this is true', type: 'code', code: 'filter', showIf: 'mfa.enabled', help: "A rule about the account, such as email != ''. Empty asks everyone." },
    { key: '', label: 'Login alert', type: 'heading' },
    { key: 'authAlert.enabled', label: 'Email an account when someone signs in to it from a new location', type: 'bool' },
  ]
}

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    ctx.meta('title', c.name)
    const fields = methods(coll)
    const now = { ...values(coll, [...password, ...fields]), [identity]: coll.passwordAuth.identityFields }
    const all = c.name === superusers || !coll.oauth2.providers.length ? [] : known(ctx)
    return {
      parents: crumbs(), tabs: tabs(ctx, c, 'Sign-in'), c, coll, password, fields, identity, choices: identityFields(coll), values: now, was: print(now), errors: {}, more: [], problem: '',
      oauth2: c.name !== superusers,
      providers: coll.oauth2.providers.map((p: any) => {
        const its = all.find((k) => k.name === p.name)
        return { name: p.name, label: p.displayName || its?.displayName || p.name, clientId: p.clientId, logo: its && logo(its) }
      }),
      emails: Object.entries(emails).map(([name, e]) => ({ name, label: e.label, subject: at(coll, e.path).subject })),
    }
  },
  post(ctx) {
    const { c, coll, fields, values: now } = ctx.data
    const all = [...password, ...fields]
    const { saved, ...again } = save(ctx, all, { now, coll: () => coll, typed: (sent) => ({ [identity]: [...(sent[identity] ?? [])] }) }, (change, typed) => {
      const answer = Object.keys(change).length ? ctx.pb().collections.update(c.id, change) : coll
      // PocketBase has rules of its own for some collections, and may keep an option as it was
      const kept = all.filter((f) => f.type === 'bool' && at(answer, f.key) !== typed[f.key])
      return kept.map((f) => `"${f.label}" ${at(answer, f.key) ? 'on' : 'off'}`)
    })
    if (!saved) return again
    return ctx.res.redirect(href(c, 'sign-in'), { status: 303, flash: 'Saved.' + (saved.length ? ` PocketBase keeps ${saved.join(' and ')} for this collection.` : '') })
  },
} satisfies pages.Handlers
