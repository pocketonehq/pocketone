// One record. The pages under records/[id]/ delete and duplicate it, and for an account do what an admin does for its owner.
import { cameFrom, collection, crumbs, label, record, recordHref, withBack } from '../../_private/records'
import { filled, save } from '../../_private/form'
import { locked } from 'superdash'
import { isMe, staySignedIn } from 'session'

export default {
  load(ctx) {
    const c = collection(ctx)
    const rec = record(ctx, c)
    const name = label(c, rec)
    ctx.meta('title', name === rec.id ? `Record in ${c.name}` : name) // its id is below the title
    const linked = c.auth ? ctx.pb().collection('_externalAuths').getFullList({ filter: ctx.pb().filter('collectionRef={:c} && recordRef={:id}', { c: c.id, id: rec.id }) }) : []
    const back = cameFrom(ctx, c), unlocked = ctx.req.query('unlock') !== undefined
    const at = (path = '', query = {}) => withBack(recordHref(c, rec.id) + path, c, back, query)
    return { parents: crumbs([c.name, back]), c, rec, linked, locked: locked(ctx) && !unlocked, back, at, self: at('', unlocked ? { unlock: '1' } : {}), errors: {}, ...(c.view ? {} : filled(c, rec, ctx.app.findRecordById(c.name, rec.id))) }
  },
  post(ctx) {
    const { c, rec, back, at } = ctx.data
    if (c.view) throw ctx.httpError(404)
    const { saved, ...again } = save(ctx, c, rec.id)
    if (saved) {
      if (isMe(ctx, c, rec.id)) staySignedIn(ctx)
      const stays = !!ctx.req.event.request.postForm.stay?.[0] // Ctrl+S
      return ctx.res.redirect(stays ? at() : back, { status: 303, flash: `Saved ${label(c, saved)}.` })
    }
    ctx.res.status(400)
    return again
  },
} satisfies pages.Handlers
