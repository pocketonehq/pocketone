// Takes a folder from add.js, a file at a time ({ source, path, text }), then { source, keep }: every path it has now.
import { tell, why } from 'buckets'

export default {
  post(ctx) {
    const { source, path, text, keep } = ctx.req.body(), bucket = ctx.params.bucket
    try {
      if (keep) tell(ctx, 'prune', { bucket, source, keep })
      else tell(ctx, 'put', { bucket, source, path, text })
    } catch (e) {
      return ctx.res.json(400, { message: why(e) })
    }
    return ctx.res.json({})
  },
} satisfies pages.Handlers
