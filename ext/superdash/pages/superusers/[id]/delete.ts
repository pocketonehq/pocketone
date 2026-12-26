// Asks before deleting a superuser, then deletes it. PocketBase refuses the only one.
import { refused } from 'api'
import { isMe } from 'session'
import { accounts, parents, superuser } from '../_private/superusers'

export default {
  load(ctx) {
    const who = superuser(ctx)
    ctx.meta('title', 'Delete superuser')
    return { parents: parents({ label: who.email, href: '/_/superusers/' + who.id }), who, me: isMe(ctx, { name: '_superusers' }, who.id), problem: '' }
  },
  post(ctx) {
    const { who, me } = ctx.data
    try {
      accounts(ctx).delete(who.id)
    } catch (e) {
      ctx.res.status(400)
      return { problem: refused(e).problem }
    }
    return me ? ctx.res.redirect('/_/', 303) : ctx.res.redirect('/_/superusers', { status: 303, flash: `Deleted ${who.email}.` })
  },
} satisfies pages.Handlers
