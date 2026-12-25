// Asks before deleting an index, then deletes it.
import { collection, crumbs, href } from '../../../_private/records'
import { full, indexName, indexUnique, notView, others, refused } from '../../../_private/schema'

export default {
  load(ctx) {
    const c = notView(ctx, collection(ctx))
    const coll = full(ctx, c), name = ctx.params.index
    const saved = coll.indexes.find((sql: string) => indexName(sql) === name)
    if (!saved) throw ctx.httpError(404)
    ctx.meta('title', 'Delete')
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')], [name, href(c, 'indexes', name)]), c, coll, name, saved, unique: indexUnique(saved), more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, saved } = ctx.data
    const again = (e: any) => (ctx.res.status(400), e)
    if ((ctx.req.body().was ?? '').replace(/\r\n?/g, '\n') !== saved) return again({ problem: 'Someone else changed this index while you had it open. This is how it is now.' })
    try {
      ctx.pb().collections.update(c.id, { indexes: coll.indexes.filter((sql: string) => sql !== saved) })
    } catch (e) {
      const { problem, errors } = refused(e)
      return again({ problem, more: others(coll, errors) })
    }
    return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: 'Deleted the index.' })
  },
} satisfies pages.Handlers
