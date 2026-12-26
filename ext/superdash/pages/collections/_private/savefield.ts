// Adds or changes one field, keeping the others as they are now. A new one starts from another with from, that one's id.
import { blank, options, shown, typed, types } from './fieldtypes'
import { locked } from 'superdash'
import { api, collection, collections, crumbs, href, many } from './records'
import { asking, full, meanwhile, notView, others, print, records, refused, renaming } from './schema'

export function load(ctx: pages.Context, id?: string, from?: string) {
  const c = notView(ctx, collection(ctx))
  const coll = full(ctx, c)
  const i = coll.fields.findIndex((f: any) => f.id === id)
  const source = coll.fields.find((f: any) => f.id === from && !f.system)
  const type = source?.type ?? ctx.req.query('type') ?? ''
  if (from ? !source : id ? i < 0 : !Object.hasOwn(types, type)) throw ctx.httpError(404)
  const f = id ? coll.fields[i] : source ? { ...source, id: undefined, name: source.name + '_copy' } : blank(type)
  // a new one goes after the others, before the automatic dates at the end
  const after = id ? coll.fields[i - 1] : source ?? coll.fields.findLast((f: any) => f.type !== 'autodate')
  ctx.meta('title', id ? f.name : source ? `Duplicate ${source.name}` : 'New field')
  return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), c, coll, f, locked: locked(ctx), name: f.name, options: options(f), was: print(f), after: after?.id ?? '', placed: after?.id ?? '',
    raw: Object.fromEntries(options(f).map((o) => [o.name, shown(o, f)])), collections: collections(ctx), errors: {}, more: [], problem: '' }
}

export function post(ctx: pages.Context, id?: string) {
  const { c, coll, f, was } = ctx.data
  const body = ctx.req.body()
  const { field, raw, errors } = typed(ctx, f)
  const kept = { name: field.name, raw, was, after: body.after, placed: body.placed, errors }
  const again = (e: any) => (ctx.res.status(400), { ...kept, ...e })
  if (Object.keys(errors).length) return again({ problem: "This wasn't saved. Check the options below." })
  if (id && body.was !== was) return again({ problem: meanwhile })

  // both are asked at once, and an answer to one stays while the other is asked
  const change = id && field.name !== f.name && /^\w+$/.test(field.name) ? renaming(coll, f.name, field.name) : undefined
  const lose = id && many(f) && !many(field) ? api(ctx, c).getList(1, 1, { filter: `${f.name}:length > 1` }).totalItems : 0
  if ((lose && !body.lose) || (change && body.confirm !== print([f.name, field.name]))) {
    const ask = { lose, agreed: !!body.lose, rename: change && asking(ctx, c, 'field', f.name, field.name, change) }
    if (!lose || body.lose) return { ...kept, ...ask }
    return again({ ...ask, problem: `This wasn't saved. ${records(lose)} in ${c.name} ${lose === 1 ? 'has' : 'have'} more than one in ${f.name}. Tick the box at the end of the form to lose all but the last.` })
  }

  const fields = coll.fields.filter((x: any) => x.id !== id)
  let at = coll.fields.findIndex((x: any) => x.id === id)
  if (!id || body.after !== body.placed) at = fields.findIndex((x: any) => x.id === body.after) + 1
  fields.splice(at, 0, field)
  try {
    ctx.pb().collections.update(c.id, { fields, ...change })
  } catch (e) {
    const { problem, errors: all } = refused(e)
    const mine: any = {}, more: any = {}
    for (const [path, message] of Object.entries(all)) {
      const option = path.startsWith(`fields.${at}.`) ? path.split('.')[2] : ''
      if (option in raw || option === 'name') mine[option] = message
      else more[path] = message
    }
    return again({ problem, errors: mine, more: others({ ...coll, fields }, more) })
  }
  return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: id ? 'Saved.' : `Added ${field.name}.` })
}
