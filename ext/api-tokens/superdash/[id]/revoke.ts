// Asks before revoking a token, then does.
import { refused } from 'api'
import { crumbs, home, revoke, tokens } from '../_private/tokens'

export default {
  load(ctx) {
    const token = tokens(ctx).find((t) => t.id === ctx.params.id)
    if (!token) throw ctx.httpError(404)
    ctx.meta('title', 'Revoke')
    return { parents: crumbs, token }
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
