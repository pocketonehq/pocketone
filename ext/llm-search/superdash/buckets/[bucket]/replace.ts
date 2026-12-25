// Uploads a new version of a file or zip, whatever it's called now.
import { below, bucket, href, own, replaceable, source, why } from 'buckets'

export default {
  load(ctx) {
    const b = bucket(ctx), s = source(ctx)
    if (!replaceable(s)) throw ctx.httpError(404)
    return { ...below(ctx, b, 'New version'), s }
  },
  post(ctx) {
    const { b, s } = ctx.data
    const file = ctx.req.files('file')[0]
    if (!file) return (ctx.res.status(400), { problem: 'Choose a file.' })
    try {
      ctx.pb().send(own + 'upload', { method: 'POST', body: { bucket: b.name, replace: s.name, file } })
    } catch (e) {
      ctx.res.status(400)
      return { problem: why(e) }
    }
    return ctx.res.redirect(href(b.name), { status: 303, flash: `Replaced ${s.name} with ${file.originalName}.` })
  },
} satisfies pages.Handlers
