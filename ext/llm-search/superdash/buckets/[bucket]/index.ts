// A bucket's sources.
import { ask, bucket, bucketTab, sources } from 'buckets'

const perPage = 100

export const load = (ctx: pages.Context) => {
  const b = bucket(ctx), all = sources(ctx), { model } = ask(ctx, 'status')
  const last = Math.max(1, Math.ceil(all.length / perPage)), page = Math.min(last, Math.max(1, Math.floor(Number(ctx.req.query('page'))) || 1))
  return { ...bucketTab(ctx, b, 'Sources'), rows: all.slice((page - 1) * perPage, page * perPage), page, last, model, busy: (b.pending && model) || all.some((s) => s.status === 'reading') }
}
