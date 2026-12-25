// A bucket's documents, or one source's with ?source=.
import { ask, below, bucket, bucketTab, own, source } from 'buckets'

export const load = (ctx: pages.Context) => {
  const b = bucket(ctx), name = ctx.req.query('source')
  if (name) source(ctx) // a 404 without it
  const found = ctx.pb().send(own + 'documents', { query: { bucket: b.name, source: name ?? '', page: ctx.req.query('page') ?? '' } })
  return { ...(name ? below(ctx, b, name) : bucketTab(ctx, b, 'Documents')), source: name, ...found, model: ask(ctx, 'status').model }
}
