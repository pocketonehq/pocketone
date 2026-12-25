// The mail a template sent, or is about to.
import { pageOf, templateSends } from '../../_private/mail'
import { act, template } from '../../_private/template'

const statuses = ['queued', 'held', 'sent', 'skipped', 'failed', 'canceled']

export default {
  load(ctx) {
    const page = template(ctx, 'sends'), at = pageOf(ctx)
    const status = statuses.find((s) => s === ctx.req.query('status')) ?? ''
    const { items, totalItems, totalPages } = ctx.pb().collection(templateSends).getList(at, 50, { filter: ctx.pb().filter('template = {:id}' + (status && ' && status = {:status}'), { id: page.t.id, status }), sort: '-created' })
    return { ...page, statuses, status, rows: items, total: totalItems, page: at, last: totalPages }
  },
  post: (ctx) => act(ctx),
} satisfies pages.Handlers
