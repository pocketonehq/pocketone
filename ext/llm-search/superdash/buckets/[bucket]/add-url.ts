// Adds a web page or a Git repository.
import { below, bucket, href, replaces, sources, tell, why } from 'buckets'

export default {
  load(ctx) {
    const b = bucket(ctx)
    return { ...below(ctx, b, 'Web page or Git repository', { label: 'Add', href: href(b.name, 'add') }), url: '', kind: '', every: 'day' }
  },
  post(ctx) {
    const { b } = ctx.data, body = ctx.req.body()
    const url = String(body.url ?? '').trim(), kind = body.kind ?? '', every = body.every ?? ''
    const again = (more: any) => (ctx.res.status(400), { url, kind, every, ...more })
    const question = replaces(sources(ctx), url)
    if (question && body.sure !== url) return again({ question })
    try {
      tell(ctx, 'add-url', { bucket: b.name, url, kind, every })
    } catch (e) {
      return again({ problem: why(e) })
    }
    return ctx.res.redirect(href(b.name), { status: 303, flash: `Added ${url}. It's read in the background.` })
  },
} satisfies pages.Handlers
