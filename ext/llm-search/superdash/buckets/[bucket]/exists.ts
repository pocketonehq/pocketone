// Tells add.js what to ask before it adds a file or folder with this name; '' for nothing.
import { bucket, replaces, sources } from 'buckets'

export default {
  post(ctx) {
    bucket(ctx)
    return ctx.res.json({ question: replaces(sources(ctx), String(ctx.req.body().name)) })
  },
} satisfies pages.Handlers
