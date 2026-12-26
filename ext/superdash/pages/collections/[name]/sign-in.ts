// How the accounts of a collection sign in: the methods here, and the providers, emails and tokens on pages of their own.
import { at } from 'appsettings'
import { print } from 'api'
import type { Input } from 'inputs'
import { crumbs, href } from '../_private/records'
import { indexOn, indexUnique, tabs } from '../_private/schema'
import { accounts, emails, save, superusers, values } from '../_private/signin'
import { known, logo } from '../_private/providers'

const identity = 'passwordAuth.identityFields'

// A switch with a title and what it does, and the options that matter while it's on.
type Method = { key: string; title: string; label: string; help?: string; fields?: Input[] }
// PocketBase takes a field that has a unique index of its own.
function identityFields(coll: any): string[] {
  const alone = coll.indexes.filter(indexUnique).map((sql: string) => /^\(\s*["'[]?(\w+)["'\]]?(?:\s+COLLATE\s+\w+)?(?:\s+(?:ASC|DESC))?\s*\)/i.exec(indexOn(sql))?.[1].toLowerCase())
  const can = coll.fields.filter((f: any) => f.name === 'email' || (!f.hidden && alone.includes(f.name.toLowerCase()))).map((f: any) => f.name)
  return [...new Set<string>([...coll.passwordAuth.identityFields, ...can])]
}

function mapped(coll: any): Input[] {
  const own = coll.fields.filter((f: any) => !['id', 'email', 'emailVisibility', 'verified', 'tokenKey', 'password'].includes(f.name))
  const into = (key: string, label: string, more: string[] = []): Input => ({
    key: 'oauth2.mappedFields.' + key, label, type: 'select',
    options: [{ value: '', label: "Don't save it" }, ...own.filter((f: any) => ['text', 'editor', 'url', 'email', 'json', ...more].includes(f.type)).map((f: any) => ({ value: f.name }))],
  })
  return [into('name', 'Full name, in the field'), into('avatarURL', 'Picture, in the field', ['file']), into('id', 'Id at the provider, in the field'), into('username', 'Username, in the field')]
}

function methods(coll: any): Method[] {
  const isSuperusers = coll.name === superusers
  return [
    { key: 'passwordAuth.enabled', title: 'Password', label: 'Sign in with a password.', fields: [] },
    ...(isSuperusers ? [] : [{ key: 'oauth2.enabled', title: 'OAuth2', label: 'Sign in with an account somewhere else, such as Google or GitHub.', fields: mapped(coll) }]),
    { key: 'otp.enabled', title: 'One-time password (OTP)', label: 'Sign in with a code sent by email.', help: isSuperusers ? 'Superusers can only have it together with multi-factor authentication, so turn both on or off.' : undefined, fields: [
      { key: 'otp.duration', label: 'Seconds a code works', type: 'number', min: 1 },
      { key: 'otp.length', label: 'Digits in a code', type: 'number', min: 1 },
    ] },
    { key: 'mfa.enabled', title: 'Multi-factor authentication (MFA)', label: 'Ask for two different methods.', help: 'An account signs in with any two of the ones above that are on.', fields: [
      { key: 'mfa.duration', label: 'Seconds between the first and the second, at most', type: 'number', min: 1 },
      { key: 'mfa.rule', label: 'Only when this is true', type: 'code', code: 'filter', help: "A rule about the account, such as email != ''. Empty asks everyone." },
    ] },
    { key: 'authAlert.enabled', title: 'Login alert', label: 'Email an account when someone signs in to it from a new location.' },
  ]
}
const inputs = (list: Method[]): Input[] => list.flatMap(({ key, title, fields = [] }) => [{ key, label: title, type: 'bool' }, ...fields])

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    ctx.meta('title', c.name)
    const list = methods(coll), fields = inputs(list)
    const now = { ...values(coll, fields), [identity]: coll.passwordAuth.identityFields }
    const all = c.name === superusers || !coll.oauth2.providers.length ? [] : known(ctx)
    return {
      parents: crumbs(), tabs: tabs(ctx, c, 'Sign-in'), c, coll, methods: list, fields, identity, choices: identityFields(coll), values: now, was: print(now), errors: {}, more: [], problem: '',
      providers: coll.oauth2.providers.map((p: any) => {
        const its = all.find((k) => k.name === p.name)
        return { name: p.name, label: p.displayName || its?.displayName || p.name, clientId: p.clientId, logo: its && logo(its) }
      }),
      emails: Object.entries(emails).map(([name, e]) => ({ name, label: e.label, subject: at(coll, e.path).subject })),
    }
  },
  post(ctx) {
    const { c, coll, fields, values: now } = ctx.data
    const { saved, ...again } = save(ctx, fields, { now, coll: () => coll, typed: (sent) => ({ [identity]: [...(sent[identity] ?? [])] }) }, (change, typed) => {
      const answer = Object.keys(change).length ? ctx.pb().collections.update(c.id, change) : coll
      // PocketBase has rules of its own for some collections, and may keep an option as it was
      const kept = fields.filter((f: Input) => f.type === 'bool' && at(answer, f.key) !== typed[f.key])
      return kept.map((f: Input) => `"${f.label}" ${at(answer, f.key) ? 'on' : 'off'}`)
    })
    if (!saved) return again
    return ctx.res.redirect(href(c, 'sign-in'), { status: 303, flash: 'Saved.' + (saved.length ? ` PocketBase keeps ${saved.join(' and ')} for this collection.` : '') })
  },
} satisfies pages.Handlers
