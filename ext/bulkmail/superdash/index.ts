// The campaigns.
import { campaigns, pageOf, runs, total } from './_private/mail'

export const load = (ctx: pages.Context) => {
  const page = pageOf(ctx)
  const { items, totalPages } = ctx.pb().collection(campaigns).getList(page, 50, { sort: '-created', expand: 'topic' })
  for (const c of items) if (c.repeat_days) c.runs = total(ctx, runs, "campaign = {:id} && started_at != ''", { id: c.id })
  return { rows: items, page, last: totalPages }
}
