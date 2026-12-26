// Asks before revoking a token, then does.
import { refused } from 'api'
import { crumbs, home, revoke, token } from '../_private/tokens'

export default {
  load(ctx) {
    ctx.meta('title', 'Revoke token')
    return { parents: crumbs, token: token(ctx) }
  },
  post(ctx) {
    try {
      revoke(ctx, ctx.data.token.id)
    } catch (e) {
      ctx.res.status(400)
      return refused(e)
    }
    return ctx.res.redirect(home, { status: 303, flash: 'Token revoked.' })
  },
} satisfies pages.Handlers
