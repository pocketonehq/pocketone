// Asks before taking a source out of a bucket.
import { below, bucket, href, source, tell } from 'buckets'

export default {
  load: (ctx) => ({ ...below(ctx, bucket(ctx), 'Remove source'), s: source(ctx) }),
  post(ctx) {
    const { b, s } = ctx.data
    tell(ctx, 'remove', { bucket: b.name, sources: [s.name] })
    return ctx.res.redirect(href(b.name), { status: 303, flash: `Removed ${s.name}.` })
  },
} satisfies pages.Handlers
