// The topics readers can unsubscribe from, in the order their preferences page has them.
import { refused } from 'api'
import { allTopics, campaigns, done, templates, topics, total, unsubscribes } from '../_private/mail'

export default {
  load(ctx) {
    const rows = allTopics(ctx)
    for (const t of rows) {
      const n = (collection: string) => total(ctx, collection, 'topic = {:id}', { id: t.id })
      t.used = n(campaigns) + n(templates)
      t.gone = n(unsubscribes)
    }
    return { rows, name: '', description: '', errors: {} }
  },
  post(ctx) {
    const sent = ctx.req.event.request, { rows } = ctx.data, col = ctx.pb().collection(topics)
    const up = sent.postFormValue('up'), down = sent.postFormValue('down')
    const typed = { name: sent.postFormValue('name').trim(), description: sent.postFormValue('description').trim() }
    try {
      if (!up && !down) {
        col.create(typed)
        return done(ctx, ctx.req.url.pathname, `Added ${typed.name}.`)
      }
      const at = rows.findIndex((t: any) => t.id === (up || down)), to = at + (up ? -1 : 1)
      if (rows[at] && rows[to]) {
        ;[rows[at], rows[to]] = [rows[to], rows[at]]
        rows.forEach((t: any, i: number) => t.sort !== i + 1 && col.update(t.id, { sort: i + 1 }))
      }
      return ctx.res.redirect(ctx.req.url.pathname, 303)
    } catch (e) {
      ctx.res.status(400)
      return { ...refused(e), ...typed }
    }
  },
} satisfies pages.Handlers
