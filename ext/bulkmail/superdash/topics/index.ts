// The topics readers can unsubscribe from, in the order their preferences page has them.
import { allTopics, campaigns, no, templates, topics, total, unsubscribes } from '../_private/mail'

export default {
  load(ctx) {
    const rows = allTopics(ctx)
    for (const t of rows) {
      const n = (collection: string) => total(ctx, collection, 'topic = {:id}', { id: t.id })
      t.used = n(campaigns) + n(templates)
      t.gone = n(unsubscribes)
    }
    return { rows }
  },
  post(ctx) {
    const sent = ctx.req.event.request, { rows } = ctx.data, col = ctx.pb().collection(topics)
    const up = sent.postFormValue('up'), down = sent.postFormValue('down')
    try {
      const at = rows.findIndex((t: any) => t.id === (up || down)), to = at + (up ? -1 : 1)
      if (rows[at] && rows[to]) {
        ;[rows[at], rows[to]] = [rows[to], rows[at]]
        rows.forEach((t: any, i: number) => t.sort !== i + 1 && col.update(t.id, { sort: i + 1 }))
      }
      return ctx.res.redirect(ctx.req.url.pathname, 303)
    } catch (e) {
      return no(ctx, e)
    }
  },
} satisfies pages.Handlers
