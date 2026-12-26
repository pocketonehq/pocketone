// How sales are going: what's left to set up while nobody has bought anything, then the numbers, what needs someone's
// attention and the latest changes.
import { EVENTS, ITEMS } from './_private/billing'
import { named } from './_private/owners'
import { steps } from './_private/setup'

const totals = [['Active', 'active'], ['Trialing', 'trialing'], ['Cancelling', 'cancelling'], ['Paid orders', 'paid']]
const troubles = [
  ['past_due', 'Past due', 'A payment failed, and the processor is trying again.'],
  ['unpaid', 'Unpaid', 'The processor stopped trying, so these give nothing now.'],
  ['disputed', 'Disputed', 'The buyer asked their bank for the money back.'],
]

export const load = (ctx: pages.Context) => {
  const pb = ctx.pb(), items = pb.collection(ITEMS)
  const latest = items.getList(1, 8, { sort: '-updated', skipTotal: true }).items
  const howMany = (status: string) => items.getList(1, 1, { filter: `status='${status}'`, fields: 'id' }).totalItems
  const week = new Date(Date.now() - 7 * 24 * 3600e3)
  const failed = pb.collection(EVENTS).getList(1, 1, { sort: '-created', filter: pb.filter("error!='' && created>={:week}", { week }) })
  const customers = '/_/billing/customers?status='
  return {
    steps: steps(ctx),
    latest,
    names: named(ctx, latest),
    totals: !latest.length ? [] : totals.map(([label, status]) => ({ label, href: customers + status, n: howMany(status) })).filter((t) => t.n),
    attention: [
      ...(latest.length ? troubles.map(([status, label, text]) => ({ label, text, href: customers + status, n: howMany(status) })) : []),
      { label: 'Webhook errors this week', text: failed.items[0]?.error, href: '/_/billing/events?errors=on', n: failed.totalItems },
    ].filter((a) => a.n),
  }
}
