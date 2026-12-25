// A few records to choose for a relation, as inputs for its form (records.js asks for them).
import { collection, find } from '../_private/records'

export const load = (ctx: pages.Context) => {
  const to = collection(ctx)
  const { q = '', name = '', type } = ctx.req.query()
  ctx.res.layout(false)
  try {
    const { items, totalItems } = find(ctx, to, { search: q.trim(), perPage: 20 })
    return { to, rows: items, more: totalItems - items.length, name, type: type === 'radio' ? 'radio' : 'checkbox' }
  } catch (e: any) {
    if (e.status !== 400) throw e
    return { to, rows: [], more: 0, name, type: 'radio' }
  }
}
