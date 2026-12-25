// Who can do what with a collection's records through the API.
import { collection, crumbs, href } from '../_private/records'
import { full, meanwhile, others, print, refused, rulesOf, tabs, type rules } from '../_private/schema'

// A rule as text: who can when it isn't a filter.
const said = (r: (typeof rules)[number], v: string | null) => (v ? { rule: v } : { who: v === null ? r.nobody ?? 'Superusers only' : r.anyone || 'Anyone, signed in or not' })

export default {
  load(ctx) {
    const c = collection(ctx)
    const coll = full(ctx, c)
    ctx.meta('title', c.name)
    return {
      parents: crumbs(), tabs: tabs(ctx, c, 'Rules'), c, coll, rules: rulesOf(c), errors: {}, more: [], problem: '',
      typed: Object.fromEntries(rulesOf(c).map(({ name }) => [name, { who: coll[name] === null ? 'superusers' : coll[name] === '' ? 'anyone' : 'some', rule: coll[name] ?? '', print: print(coll[name]) }])),
    }
  },
  post(ctx) {
    const { c, coll } = ctx.data
    const body = ctx.req.body(), change: any = {}, typed: any = {}, errors: any = {}
    for (const { name } of rulesOf(c)) {
      const who = body['who.' + name], rule = (body['rule.' + name] ?? '').replace(/\r\n?/g, '\n').trim()
      const now = print(coll[name])
      const t = (typed[name] = { who, rule, print: body['print.' + name] })
      // an empty rule would let anyone in, so that has to be chosen
      if (who === 'some' && !rule) errors[name] = 'Write the rule, or choose who else can.'
      else if (!['superusers', 'anyone', 'some'].includes(who)) errors[name] = 'Choose who can.'
      const value = who === 'superusers' ? null : who === 'anyone' ? '' : rule
      if (print(value) === t.print || print(value) === now) continue
      if (t.print !== now) {
        errors[name] ??= meanwhile
        t.print = now
      }
      change[name] = value
    }
    if (Object.keys(errors).length) {
      ctx.res.status(400)
      return { typed, errors, problem: "This wasn't saved. Check the rules below." }
    }
    // like PocketBase's own dashboard, only an app on https asks, since that is usually a live one
    const changed = rulesOf(c).filter(({ name }) => name in change).map((r) => ({ label: r.label, from: said(r, coll[r.name]), to: said(r, change[r.name]) }))
    if (changed.length && ctx.req.url.origin.startsWith('https:') && body.confirm !== print(changed)) return { typed, changed, confirm: print(changed) }
    try {
      if (Object.keys(change).length) ctx.pb().collections.update(c.id, change)
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { typed, errors, problem, more: others(coll, Object.fromEntries(Object.entries(errors).filter(([k]) => !(k in typed)))) }
    }
    return ctx.res.redirect(href(c, 'rules'), { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
