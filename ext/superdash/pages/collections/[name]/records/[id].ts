// One record. For an account, records/[id]/[action].ts has the things an admin does for its owner.
import { collection, crumbs, href, label, record, recordHref } from '../../_private/records'
import { filled, save } from '../../_private/form'
import { locked } from 'superdash'
import { isMe, staySignedIn } from 'session'

export default {
  load(ctx) {
    const c = collection(ctx)
    const rec = record(ctx, c)
    ctx.meta('title', label(c, rec))
    const linked = c.auth ? ctx.pb().collection('_externalAuths').getFullList({ filter: ctx.pb().filter('collectionRef={:c} && recordRef={:id}', { c: c.id, id: rec.id }) }) : []
    return { parents: crumbs([c.name, href(c)]), c, rec, linked, locked: locked(ctx) && ctx.req.query('unlock') === undefined, errors: {}, ...(c.view ? {} : filled(c, rec, ctx.app.findRecordById(c.name, rec.id))) }
  },
  post(ctx) {
    const { c, rec } = ctx.data
    if (c.view) throw ctx.httpError(404)
    const { saved, ...again } = save(ctx, c, rec.id)
    if (saved) {
      if (isMe(ctx, c, rec.id)) staySignedIn(ctx)
      return ctx.res.redirect(recordHref(c, rec.id), { status: 303, flash: 'Saved.' })
    }
    ctx.res.status(400)
    return again
  },
} satisfies pages.Handlers
