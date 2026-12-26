// Adds a record (add.ets), empty or with another one's values.
import { cameFrom, collection, crumbs, label, record, withBack } from './records'
import { filled, save } from './form'

export const add = (copies: boolean): pages.Handlers => ({
  load(ctx) {
    const c = collection(ctx)
    if (c.view) throw ctx.httpError(404)
    const back = cameFrom(ctx, c), from = copies ? record(ctx, c) : undefined
    const { raw } = from ? filled(c, from, ctx.app.findRecordById(c.name, from.id)) : filled(c, {})
    raw.id = '' // its own
    ctx.meta('title', from ? `Duplicate ${label(c, from)}` : 'New record')
    return { parents: crumbs([c.name, back]), c, raw, errors: {}, copies, self: withBack(ctx.req.url.pathname, c, back), back }
  },
  post(ctx) {
    const { c, back } = ctx.data
    const { saved, ...again } = save(ctx, c)
    if (saved) return ctx.res.redirect(back, { status: 303, flash: `Added ${label(c, saved)}.` })
    ctx.res.status(400)
    return again
  },
})
