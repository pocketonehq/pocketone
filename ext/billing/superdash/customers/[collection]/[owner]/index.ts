// What one customer has.
import { crumbs, customer } from '../../../_private/customer'

export const load = (ctx: pages.Context) => {
  const c = customer(ctx)
  ctx.meta('title', c.name)
  return { parents: crumbs(), c }
}
