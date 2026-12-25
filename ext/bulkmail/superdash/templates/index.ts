// The mail templates.
import { no, templateHref, templates, templateSends, total } from '../_private/mail'

export default {
  load(ctx) {
    const rows = ctx.pb().collection(templates).getFullList({ sort: 'name', expand: 'topic' })
    const since = new Date(Date.now() - 7 * 864e5).toISOString().replace('T', ' ')
    for (const t of rows) t.sends = total(ctx, templateSends, 'template = {:id} && created >= {:since}', { id: t.id, since })
    return { rows }
  },
  post(ctx) {
    const taken = ctx.data.rows.map((t: any) => t.name)
    let name = 'new-template'
    for (let n = 2; taken.includes(name); n++) name = 'new-template-' + n
    try {
      return ctx.res.redirect(templateHref(ctx.pb().collection(templates).create({ name, transactional: true, vars: {} }).id), 303)
    } catch (e) {
      return no(ctx, e)
    }
  },
} satisfies pages.Handlers
