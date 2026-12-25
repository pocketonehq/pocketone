// Changes or deletes an index.
import { collection, crumbs, href } from '../../_private/records'
import { full, indexName, meanwhile, notView, others, refused } from '../../_private/schema'

export default {
  load(ctx) {
    const c = notView(ctx, collection(ctx))
    const coll = full(ctx, c)
    const saved = coll.indexes.find((sql: string) => indexName(sql) === ctx.params.index)
    if (!saved) throw ctx.httpError(404)
    ctx.meta('title', ctx.params.index)
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), c, coll, saved, sql: saved, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, saved } = ctx.data
    const body = ctx.req.body(), sql = (body.sql ?? '').replace(/\r\n?/g, '\n').trim(), remove = body.action === 'delete'
    const again = (e: any) => (ctx.res.status(400), { sql, ...e })
    if ((body.was ?? '').replace(/\r\n?/g, '\n') !== saved) return again({ problem: meanwhile })
    const indexes = coll.indexes.flatMap((x: string) => (x !== saved ? [x] : remove ? [] : [sql]))
    try {
      ctx.pb().collections.update(c.id, { indexes })
    } catch (e) {
      const { problem, errors } = refused(e)
      return again({ problem, more: others({ ...coll, indexes }, errors) })
    }
    return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: remove ? 'Deleted the index.' : 'Saved.' })
  },
} satisfies pages.Handlers
