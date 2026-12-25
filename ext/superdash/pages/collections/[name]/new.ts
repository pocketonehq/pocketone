// Adds a record, starting from another one's values with ?from=<id>.
import { collection, crumbs, href, record, recordHref } from '../_private/records'
import { filled, save } from '../_private/form'

export default {
  load(ctx) {
    const c = collection(ctx)
    if (c.view) throw ctx.httpError(404)
    const from = ctx.req.query('from')
    const { raw } = from ? filled(c, record(ctx, c, from), ctx.app.findRecordById(c.name, from)) : filled(c, {})
    raw.id = '' // its own
    ctx.meta('title', from ? 'Duplicate' : 'New record')
    return { parents: crumbs([c.name, href(c)]), c, raw, errors: {}, from }
  },
  post(ctx) {
    const { c } = ctx.data
    const { saved, ...again } = save(ctx, c)
    if (saved) return ctx.res.redirect(recordHref(c, saved.id), { status: 303, flash: 'Added.' })
    ctx.res.status(400)
    return again
  },
} satisfies pages.Handlers
