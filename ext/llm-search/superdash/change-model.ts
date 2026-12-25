// Asks before changing the embedding model, since everything is embedded again.
import { ask, crumbs, root, tell, why } from 'buckets'

export default {
  load(ctx) {
    ctx.meta('title', 'Change the model')
    const to = ctx.req.query('to')
    if (ctx.req.method === 'GET' && !to) throw ctx.httpError(404)
    return { parents: crumbs({ label: 'Embedding model', href: root + '/model' }), to, chunks: ask(ctx, 'status').chunks }
  },
  post(ctx) {
    const to = ctx.req.body().to
    try {
      tell(ctx, 'set-model', { model: to })
    } catch (e) {
      ctx.res.status(400)
      return { to, problem: why(e) }
    }
    return ctx.res.redirect(root + '/model', { status: 303, flash: `Buckets now use ${to}.` })
  },
} satisfies pages.Handlers
