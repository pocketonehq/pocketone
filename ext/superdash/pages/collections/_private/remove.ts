// Asks before deleting records, then deletes them (remove.ets): the ticked ones of a list (?id=, once for each), or the
// one a page is about.
import { api, cameFrom, collection, collections, crumbs, label, record, recordHref, refusal, withBack } from './records'

export const remove = (one: boolean): pages.Handlers => ({
  load(ctx) {
    const c = collection(ctx)
    if (c.view) throw ctx.httpError(404)
    const back = cameFrom(ctx, c)
    const found = one ? [record(ctx, c)] : [...new Set(ctx.req.query('id', { all: true }))].flatMap((id) => {
      try {
        return [api(ctx, c).getOne(id)]
      } catch (e: any) {
        if (e.status === 404) return [] // gone already
        throw e
      }
    })
    const rows = found.map((r) => ({ id: r.id, label: label(c, r) }))
    // the collections whose records can go with these
    const along = collections(ctx).filter((x) => x.fields.some((f) => f.type === 'relation' && f.collectionId === c.id && f.cascadeDelete)).map((x) => x.name)
    ctx.meta('title', rows.length === 1 ? 'Delete record' : 'Delete records')
    const at = one ? withBack(recordHref(c, rows[0].id), c, back) : back
    return { parents: crumbs([c.name, back], ...(one ? [[rows[0].label, at] as [string, string]] : [])), c, rows, along, one, back, cancel: at }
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
    const deleted = rows.length === 1 ? `Deleted ${rows[0].label}.` : `Deleted ${n} ${n === 1 ? 'record' : 'records'}.`
    if (!failed.length) return ctx.res.redirect(back, { status: 303, flash: deleted })
    ctx.res.status(400)
    return { rows: failed, problem: (n ? deleted + ' ' : '') + `PocketBase didn't delete ${failed.length === 1 ? 'this one' : 'these'}.` }
  },
})
