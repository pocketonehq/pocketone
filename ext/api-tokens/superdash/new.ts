// Makes a token. Its secret is in the answer to the form and nowhere else.
import { refused } from 'api'
import { create, crumbs, grouped, rowsOf, scopes, superusers, type Row, type Scope } from './_private/tokens'

type Form = {
  name: string; days: string; ownerCollection: string; owner: string
  full: boolean // everything the owner can do, instead of the levels chosen
  levels: { [row: string]: string } // R, W or '' for no access
  only: { [scope: string]: string } // the values typed for a scope that takes them; empty for every value
}

/** The scopes chosen: each bare, which is every value, or one name=value for each value typed. */
const chosen = (rows: Row[], form: Form) => rows
  .map((r) => r[form.levels[r.name] as 'R' | 'W'])
  .filter((s): s is Scope => !!s)
  .flatMap((s) => {
    const values = (form.only[s.name] ?? '').split(/[\s,]+/).filter(Boolean)
    return values.length ? values.map((v) => `${s.name}=${v}`) : [s.name]
  })

export default {
  load(ctx) {
    const all = scopes(ctx)
    ctx.meta('title', 'New API token')
    const ownerCollection = all.collections.includes(superusers) ? superusers : all.collections[0]
    const form: Form = { name: '', days: '', ownerCollection, owner: '', full: false, levels: {}, only: {} }
    const rows = rowsOf(all.scopes)
    return { parents: crumbs, collections: all.collections, mine: ownerCollection === superusers, rows, groups: grouped(rows), form }
  },
  post(ctx) {
    const rows: Row[] = ctx.data.rows
    ctx.req.files('') // reads the form
    const sent = ctx.req.event.request.postForm ?? {}
    const typed = (name: string) => String(sent[name]?.[0] ?? '').trim()
    const form: Form = {
      name: typed('name'), days: typed('days'), ownerCollection: typed('ownerCollection'), owner: typed('owner'), full: typed('full') === 'on',
      levels: Object.fromEntries(rows.map((r) => [r.name, typed('level.' + r.name)])),
      only: Object.fromEntries(rows.flatMap((r) => [r.R, r.W]).filter((s) => s?.values).map((s) => [s!.name, typed('only.' + s!.name)])),
    }
    const again = (problem: string) => (ctx.res.status(400), { form, problem })
    const ttl = Math.round(Number(form.days) * 86400)
    if (form.days && !(ttl > 0)) return again('Enter how many days the token should last, or leave it empty for one that never expires.')
    if (!form.owner && form.ownerCollection !== superusers) return again("Enter the owner's email or id.")
    const held = form.full ? [] : chosen(rows, form)
    if (!form.full && !held.length) return again('Choose what the token can do, or give it full rights.')
    try {
      const { token, record } = create(ctx, { name: form.name, scopes: held, ttl, ownerCollection: form.owner ? form.ownerCollection : '', owner: form.owner })
      return { token, record }
    } catch (e) {
      return again(refused(e).problem)
    }
  },
} satisfies pages.Handlers
