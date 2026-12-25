// A collection's fields, indexes and name, and a view's query.
import { collection, collections, crumbs, href } from '../_private/records'
import { full, meanwhile, mentions, others, print, refused, ruleRenamed, rulesOf, tabs } from '../_private/schema'

export default {
  load(ctx) {
    const c = collection(ctx)
    const coll = full(ctx, c)
    ctx.meta('title', c.name)
    return { parents: crumbs(), tabs: tabs(ctx, c, 'Schema'), c, coll, names: Object.fromEntries(collections(ctx).map((x) => [x.id, x.name])),
      name: coll.name, query: coll.viewQuery, was: print([coll.name, coll.viewQuery]), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, was } = ctx.data
    const body = ctx.req.body()
    const name = (body.name ?? '').trim(), query = body.query?.replace(/\r\n?/g, '\n')
    const again = (e: any) => (ctx.res.status(400), { name, query, was, ...e })
    if (body.was !== was) return again({ problem: meanwhile })
    const change: any = { name, ...(c.view ? { viewQuery: query } : {}) }
    // the rules of its own that name it, as @collection.<name> or <name>_via_<field>
    if (name !== coll.name && /^\w+$/.test(name)) {
      for (const r of rulesOf(coll)) if (coll[r.name]) change[r.name] = coll[r.name].replace(new RegExp(`(@collection\\.)${coll.name}\\b|\\b${coll.name}(?=_via_)`, 'g'), (_: string, before = '') => before + name)
    }
    try {
      ctx.pb().collections.update(c.id, change)
    } catch (e) {
      const { problem, errors } = refused(e)
      return again({ problem, errors, more: others(coll, Object.fromEntries(Object.entries(errors).filter(([k]) => !['name', 'viewQuery'].includes(k)))) })
    }
    const left = name === coll.name ? [] : mentions(ctx, coll.name)
    return ctx.res.redirect(href({ name }, 'schema'), { status: 303, flash: 'Saved.' + (left.length ? ` These still mention ${coll.name}, so check them: ${left.join(', ')}.` : '') })
  },
} satisfies pages.Handlers
