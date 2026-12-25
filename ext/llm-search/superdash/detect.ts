// Tells add.js how a URL would be read: git or page.
import { tell, why } from 'buckets'

export default {
  post(ctx) {
    try {
      return ctx.res.json(tell(ctx, 'detect-url', { url: String(ctx.req.body().url) }))
    } catch (e) {
      return ctx.res.json(400, { message: why(e) })
    }
  },
} satisfies pages.Handlers
