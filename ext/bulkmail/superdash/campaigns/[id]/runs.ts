// What became of a campaign: who got it, or each time it was sent when that's more than once.
import { act, campaign } from '../../_private/campaign'
import { pageOf, runs, total } from '../../_private/mail'
import { recipients } from '../../_private/recipients'

export default {
  load(ctx) {
    const page = campaign(ctx, 'runs'), at = pageOf(ctx), c = page.c
    const list = (n: number, size: number) => ctx.pb().collection(runs).getList(n, size, { filter: ctx.pb().filter('campaign = {:id}', { id: c.id }), sort: '-n' })
    const { items, totalItems, totalPages } = list(at, 100)
    if (c.repeat_days) c.runs = total(ctx, runs, "campaign = {:id} && started_at != ''", { id: c.id })
    const only = totalItems === 1 && !c.repeat_days ? items[0] ?? list(1, 1).items[0] : null
    return only ? { ...page, ...recipients(ctx, only) } : { ...page, all: items, page: at, last: totalPages }
  },
  post: (ctx) => act(ctx),
} satisfies pages.Handlers
