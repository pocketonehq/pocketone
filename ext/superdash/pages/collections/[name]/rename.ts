// Changes a collection's name, and the rules of its own that have it.
import { collection, crumbs, href } from '../_private/records'
import { asking, full, meanwhile, others, print, refused, rulesOf } from '../_private/schema'

export default {
  load(ctx) {
    const c = collection(ctx)
    const coll = full(ctx, c)
    if (coll.system) throw ctx.httpError(404)
    ctx.meta('title', `Rename ${c.name}`)
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), c, coll, name: coll.name, was: print(coll.name), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, was } = ctx.data
    const body = ctx.req.body(), name = (body.name ?? '').trim()
    const again = (e: any) => (ctx.res.status(400), { name, ...e })
    if (body.was !== was) return again({ problem: meanwhile })
    if (name === coll.name) return ctx.res.redirect(href(c, 'schema'), { status: 303 })
    const change: any = { name }
    // the rules of its own that name it, as @collection.<name> or <name>_via_<field>
    if (/^\w+$/.test(name)) {
      for (const r of rulesOf(coll)) if (coll[r.name]) change[r.name] = coll[r.name].replace(new RegExp(`(@collection\\.)${coll.name}\\b|\\b${coll.name}(?=_via_)`, 'g'), (_: string, before = '') => before + name)
      if (body.confirm !== print([coll.name, name])) return { name, rename: asking(ctx, c, 'collection', coll.name, name, change) }
    }
    try {
      ctx.pb().collections.update(c.id, change)
    } catch (e) {
      const { problem, errors: { name: wrong, ...rest } } = refused(e)
      return again({ problem, errors: wrong ? { name: wrong } : {}, more: others(coll, rest) })
    }
    return ctx.res.redirect(href({ name }, 'schema'), { status: 303, flash: `Renamed ${coll.name} to ${name}.` })
  },
} satisfies pages.Handlers
