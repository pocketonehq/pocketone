// What the payment processors told the app, newest first.
import { EVENTS, processors } from './_private/billing'

export const load = (ctx: pages.Context) => {
  const pb = ctx.pb()
  const query = ctx.req.query()
  const { processor = '' } = query, errors = query.errors === 'on'
  const filter = [errors && "error!=''", processor && pb.filter('processor={:processor}', { processor })].filter(Boolean).join(' && ')
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)
  const found = pb.collection(EVENTS).getList(page, 100, { sort: '-created', filter })
  return { errors, processor, options: processors(ctx).processors, rows: found.items, page, last: found.totalPages, total: found.totalItems }
}
