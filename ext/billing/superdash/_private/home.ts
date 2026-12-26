// The subscriptions on the home page, and webhooks that fail. Nothing while nothing is sold.
import { num } from 'api'
import { link, stat, stats } from 'ui'
import { EVENTS, ITEMS, title } from './billing'

const most = 20000

/** The processors whose newest event of the last three days failed: they send one again until it's taken. */
function failing(ctx: pages.Context): string[] {
  const pb = ctx.pb(), since = new Date(Date.now() - 3 * 24 * 3600e3).toISOString().replace('T', ' ')
  const events = pb.collection(EVENTS).getList(1, 200, { skipTotal: true, sort: '-created', fields: 'processor,error', filter: pb.filter('created >= {:since}', { since }) }).items
  return [...new Set<string>(events.map((e: any) => e.processor))].filter((p) => events.find((e: any) => e.processor === p).error)
}

export default (ctx: pages.Context): superdash.HomeCard[] => {
  const out: superdash.HomeCard[] = failing(ctx).map((p) => ({
    todo: true, title: `Fix ${title(ctx, p)}'s webhooks`, path: `events?errors=on&processor=${encodeURIComponent(p)}`, order: 5, content: 'The latest failed, so subscriptions here may be out of date.',
  }))
  const rows = arrayOf(new DynamicModel({ status: '', n: 0 }))
  ctx.app.db().newQuery(`SELECT status, COUNT(*) AS n FROM (SELECT [[status]] AS status FROM {{${ITEMS}}} WHERE [[kind]] = 'subscription' LIMIT ${most}) GROUP BY status`).all(rows)
  const by: { [status: string]: number } = Object.fromEntries([...rows].map((r: any) => [r.status, r.n]))
  const some = (label: string, status: string) => stat(link(label, '/_/billing/customers?status=' + status), num(by[status] ?? 0))
  if (by.active || by.trialing || by.past_due) {
    out.push({ title: 'Subscriptions', path: '', order: 40, content: stats(some('Active', 'active'), by.trialing ? some('Trialing', 'trialing') : '', by.past_due ? some('Past due', 'past_due') : '') })
  }
  return out
}
