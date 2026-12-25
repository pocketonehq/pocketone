// Asks before an address comes off a list, and gets mail again.
import { listHref, row } from '../../../_private/lists'
import { done, no } from '../../../_private/mail'

export default {
  load(ctx) {
    const page = row(ctx)
    ctx.meta('title', page.list.name === 'topics' ? 'Subscribe again' : 'Remove address')
    return page
  },
  post(ctx) {
    const { list, r } = ctx.data
    try {
      ctx.pb().collection(list.collection).delete(r.id)
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, listHref(list), list.name === 'topics' ? `Subscribed ${r.email} again.` : `Removed ${r.email}.`)
  },
} satisfies pages.Handlers
