// A collection's fields and their order, its indexes, and a view's query.
import { collection, collections, crumbs, href } from '../_private/records'
import { locked } from 'superdash'
import { full, meanwhile, others, print, refused, tabs, tryQuery } from '../_private/schema'

export default {
  load(ctx) {
    const c = collection(ctx)
    const coll = full(ctx, c)
    ctx.meta('title', c.name)
    return { parents: crumbs(), tabs: tabs(ctx, c, 'Schema'), locked: locked(ctx), c, coll, names: Object.fromEntries(collections(ctx).map((x) => [x.id, x.name])),
      query: coll.viewQuery, was: print(coll.viewQuery), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, was } = ctx.data
    const body = ctx.req.body()
    if (!c.view) {
      if (body.action !== 'order') throw ctx.httpError(400)
      const order: string[] = [...(ctx.req.event.request.postForm.field ?? [])]
      const at = (f: any) => (order.includes(f.id) ? order.indexOf(f.id) : order.length) // one added meanwhile goes last
      try {
        ctx.pb().collections.update(c.id, { fields: coll.fields.toSorted((a: any, b: any) => at(a) - at(b)) })
      } catch (e) {
        const { problem, errors } = refused(e)
        ctx.res.status(400)
        return { problem, more: others(coll, errors) }
      }
      return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: 'Saved the order.' })
    }
    const query = (body.query ?? '').replace(/\r\n?/g, '\n')
    if (body.action === 'try') return { query, tried: tryQuery(ctx, query) }
    const again = (e: any) => (ctx.res.status(400), { query, was, ...e })
    if (body.was !== was) return again({ problem: meanwhile })
    try {
      ctx.pb().collections.update(c.id, { viewQuery: query })
    } catch (e) {
      const { problem, errors: { viewQuery, ...rest } } = refused(e)
      return again({ problem, errors: viewQuery ? { viewQuery } : {}, more: others(coll, rest) })
    }
    return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
