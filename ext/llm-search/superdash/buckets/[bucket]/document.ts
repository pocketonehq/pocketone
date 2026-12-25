// One document in full: ?source= and ?name=. ?whole=1 goes to its stored file.
import { ask, below, bucket, href, own } from 'buckets'

export const load = (ctx: pages.Context) => {
  const b = bucket(ctx), source = ctx.req.query('source') ?? '', name = ctx.req.query('name') ?? ''
  let found
  try {
    found = ctx.pb().send(own + 'document', { query: { bucket: b.name, source, name } })
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
  // the file is protected, and the token for it lasts a few minutes, so it's made when it's asked for
  if (ctx.req.query('whole')) return ctx.res.redirect(`${found.file}?token=${ctx.pb().files.getToken()}`)
  return { ...below(ctx, b, name, ...(source === name ? [] : [{ label: source, href: href(b.name, 'documents', { source }) }])), ...found, model: ask(ctx, 'status').model }
}
