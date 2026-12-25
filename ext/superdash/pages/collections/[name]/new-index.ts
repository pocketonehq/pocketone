// Adds an index on the ticked fields, or one written as SQL.
import { collection, crumbs, href } from '../_private/records'
import { full, newIndex, notView, others, refused } from '../_private/schema'

export default {
  load(ctx) {
    const c = notView(ctx, collection(ctx))
    ctx.meta('title', 'New index')
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), c, coll: full(ctx, c), picked: [], unique: false, sql: '', more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll } = ctx.data
    ctx.req.body() // reads the form
    const form = ctx.req.event.request.postForm ?? {}
    const picked = [...(form.field ?? [])], unique = form.unique?.[0] === 'on', sql = (form.sql?.[0] ?? '').trim()
    const again = (e: any) => (ctx.res.status(400), { picked, unique, sql, ...e })
    if (!sql && !picked.length) return again({ problem: 'Tick the fields to index.' })
    const indexes = [...coll.indexes, sql || newIndex(c.name, unique, picked)]
    try {
      ctx.pb().collections.update(c.id, { indexes })
    } catch (e) {
      const { problem, errors } = refused(e)
      return again({ problem, more: others({ ...coll, indexes }, errors) })
    }
    return ctx.res.redirect(href(c, 'schema'), { status: 303, flash: 'Added the index.' })
  },
} satisfies pages.Handlers
