// Asks before deleting a bucket.
import { below, bucket, href, root, tell } from 'buckets'

export default {
  load(ctx) {
    const b = bucket(ctx)
    return below(ctx, b, 'Delete bucket', { label: 'Settings', href: href(b.name, 'settings') })
  },
  post(ctx) {
    const { b } = ctx.data
    tell(ctx, 'delete', { name: b.name })
    return ctx.res.redirect(root + '/', { status: 303, flash: `Deleted ${b.name}.` })
  },
} satisfies pages.Handlers
