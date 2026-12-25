// Reads a source again now.
import { href, tell, why } from 'buckets'

export default {
  post(ctx) {
    const { source, page } = ctx.req.body(), bucket = ctx.params.bucket
    let flash = `Reading ${source} again.`
    try {
      tell(ctx, 'refresh', { bucket, source: String(source) })
    } catch (e) {
      flash = why(e)
    }
    return ctx.res.redirect(href(bucket, '', { page: page > 1 ? page : '' }), { status: 303, flash })
  },
} satisfies pages.Handlers
