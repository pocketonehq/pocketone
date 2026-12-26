// The mail a template sent, or is about to.
import { stateName } from '../../_private/bits'
import { pageOf, templateSends } from '../../_private/mail'
import { act, template } from '../../_private/template'

const statuses = ['queued', 'held', 'sent', 'skipped', 'failed', 'canceled'].map((value) => ({ value, label: stateName(value) }))

export default {
  load(ctx) {
    const page = template(ctx, 'sends'), at = pageOf(ctx)
    const status = statuses.find((s) => s.value === ctx.req.query('status'))?.value ?? '', q = (ctx.req.query('q') ?? '').trim()
    const { items, totalPages } = ctx.pb().collection(templateSends).getList(at, 50, { filter: ctx.pb().filter(['template = {:id}', status && 'status = {:status}', q && '(email ~ {:q} || key ~ {:q})'].filter(Boolean).join(' && '), { id: page.t.id, status, q }), sort: '-created' })
    return { ...page, statuses, status, q, rows: items, page: at, last: totalPages }
  },
  post: (ctx) => act(ctx),
} satisfies pages.Handlers
