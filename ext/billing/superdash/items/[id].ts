// An item's address, for links that only know its id: goes on to its customer.
import { customerHref, find, ITEMS } from '../_private/billing'

export const get = (ctx: pages.Context) => {
  const it = find(ctx, ITEMS, ctx.params.id)
  return ctx.res.redirect(customerHref(it.owner_collection, it.owner))
}
