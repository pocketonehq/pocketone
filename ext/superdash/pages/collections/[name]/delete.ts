// Asks before deleting records (?id=, once for each), then deletes them.
import { api, collection, crumbs, href, label, refusal } from '../_private/records'

export default {
  load(ctx) {
    const c = collection(ctx)
    if (c.view) throw ctx.httpError(404)
    const back = ctx.req.query('back') ?? ''
    const rows = [...new Set(ctx.req.query('id', { all: true }))].flatMap((id) => {
      try {
        return [api(ctx, c).getOne(id)]
      } catch (e: any) {
        if (e.status === 404) return [] // gone already
        throw e
      }
    })
    ctx.meta('title', 'Delete')
    return { parents: crumbs([c.name, href(c)]), c, rows: rows.map((r) => ({ id: r.id, label: label(c, r) })), back: href(c) + (back.startsWith('?') ? back : '') }
  },
  post(ctx) {
    const { c, rows, back } = ctx.data
    const failed: any[] = []
    for (const r of rows) {
      try {
        api(ctx, c).delete(r.id)
      } catch (e) {
        failed.push({ ...r, why: refusal(e).message })
      }
    }
    const n = rows.length - failed.length
    const deleted = `Deleted ${n} ${n === 1 ? 'record' : 'records'}.`
    if (!failed.length) return ctx.res.redirect(back, { status: 303, flash: deleted })
    ctx.res.status(400)
    return { rows: failed, problem: (n ? deleted + ' ' : '') + `PocketBase didn't delete ${failed.length === 1 ? 'this one' : 'these'}.` }
  },
} satisfies pages.Handlers
