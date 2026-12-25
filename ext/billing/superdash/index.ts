// How sales are going: totals, processors, the latest changes and webhook errors.
import { EVENTS, ITEMS, processors } from './_private/billing'

const totals = [['Active', 'active'], ['Trialing', 'trialing'], ['Past due', 'past_due'], ['Cancelling', 'cancelling'], ['Paid orders', 'paid']]

export const load = (ctx: pages.Context) => {
  const items = ctx.pb().collection(ITEMS)
  return {
    procs: processors(ctx),
    totals: totals.map(([label, status]) => ({ label, status, n: items.getList(1, 1, { filter: `status='${status}'`, fields: 'id' }).totalItems })),
    items: items.getList(1, 10, { sort: '-updated', skipTotal: true }).items,
    events: ctx.pb().collection(EVENTS).getList(1, 10, { sort: '-created', filter: "error!=''", skipTotal: true }).items,
  }
}
