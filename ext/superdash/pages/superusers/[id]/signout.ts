// Asks before signing a superuser out everywhere, then does it. Your own account stays signed in in this browser.
import { refused } from 'api'
import { isMe, staySignedIn } from 'session'
import { accounts, parents, superuser } from '../_private/superusers'

export default {
  load(ctx) {
    const who = superuser(ctx)
    ctx.meta('title', 'Sign out everywhere')
    return { parents: parents({ label: who.email, href: '/_/superusers/' + who.id }), who, me: isMe(ctx, { name: '_superusers' }, who.id), problem: '' }
  },
  post(ctx) {
    const { who, me } = ctx.data
    try {
      accounts(ctx).update(who.id, { 'tokenKey:autogenerate': '' })
    } catch (e) {
      ctx.res.status(400)
      return { problem: refused(e).problem }
    }
    if (me) staySignedIn(ctx)
    return ctx.res.redirect('/_/superusers', { status: 303, flash: me ? 'Signed out everywhere else.' : `Signed ${who.email} out everywhere.` })
  },
} satisfies pages.Handlers
