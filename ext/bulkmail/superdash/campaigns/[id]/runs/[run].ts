// One send of a campaign, and what happened to each message.
import { step } from '../../../_private/campaign'
import { campaignHref, record, runs } from '../../../_private/mail'
import { recipients } from '../../../_private/recipients'

export const load = (ctx: pages.Context) => {
  const run = record(ctx, runs, ctx.params.run)
  if (run.campaign !== ctx.params.id) throw ctx.httpError(404)
  const { c, parents } = step(ctx, `Run ${run.n}`)
  return { c, parents: [parents[0], { label: c.name, href: campaignHref(c.id, 'runs') }], ...recipients(ctx, run) }
}
