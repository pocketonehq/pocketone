// Every time a campaign was sent.
import { act, campaign } from '../../_private/campaign'
import { pageOf, runs } from '../../_private/mail'

export default {
  load(ctx) {
    const page = campaign(ctx, 'runs'), at = pageOf(ctx)
    const { items, totalPages } = ctx.pb().collection(runs).getList(at, 100, { filter: ctx.pb().filter('campaign = {:id}', { id: page.c.id }), sort: '-n' })
    return { ...page, rows: items, page: at, last: totalPages }
  },
  post: (ctx) => act(ctx),
} satisfies pages.Handlers
