// One send of a campaign, and what happened to each message.
import { step } from '../../../_private/campaign'
import { campaignHref, pageOf, record, runs, sends } from '../../../_private/mail'

const statuses = ['queued', 'sent', 'skipped', 'failed']

export const load = (ctx: pages.Context) => {
  const run = record(ctx, runs, ctx.params.run)
  if (run.campaign !== ctx.params.id) throw ctx.httpError(404)
  const { c, parents } = step(ctx, `Run ${run.n}`), page = pageOf(ctx)
  const status = statuses.find((s) => s === ctx.req.query('status')) ?? ''
  const { items, totalItems, totalPages } = ctx.pb().collection(sends).getList(page, 100, { filter: ctx.pb().filter('run = {:run}' + (status && ' && status = {:status}'), { run: run.id, status }), sort: '-updated' })
  return { c, run, parents: [...parents, { label: 'Runs', href: campaignHref(c.id, 'runs') }], statuses, status, rows: items, total: totalItems, page, last: totalPages }
}
