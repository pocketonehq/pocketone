// Asks before deleting a field, then deletes it with the indexes that use it.
import { collection, crumbs, href } from '../../../_private/records'
import { count, full, indexName, indexRenamed, notView, others, refused } from '../../../_private/schema'

export default {
  load(ctx) {
    const c = notView(ctx, collection(ctx))
    const coll = full(ctx, c)
    const f = coll.fields.find((f: any) => f.id === ctx.params.id)
    if (!f || f.system) throw ctx.httpError(404)
    const using = coll.indexes.filter((sql: string) => indexRenamed(sql, f.name, f.name + '_') !== sql)
    ctx.meta('title', 'Delete')
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')], [f.name, href(c, 'fields', f.id)]), c, coll, f, using, usingNames: using.map(indexName), n: count(ctx, c), more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, f, using } = ctx.data
    const fields = coll.fields.filter((x: any) => x.id !== f.id)
    try {
      ctx.pb().collections.update(c.id, { fields, indexes: coll.indexes.filter((sql: string) => !using.includes(sql)) })
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { problem, more: others({ ...coll, fields }, errors) }
    }
    return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: `Deleted ${f.name}.` })
  },
} satisfies pages.Handlers
