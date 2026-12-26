// The mail templates.
import { templates, templateSends, total } from '../_private/mail'

export const load = (ctx: pages.Context) => {
  const rows = ctx.pb().collection(templates).getFullList({ sort: 'name', expand: 'topic' })
  const since = new Date(Date.now() - 7 * 864e5).toISOString().replace('T', ' ')
  for (const t of rows) t.sends = total(ctx, templateSends, 'template = {:id} && created >= {:since}', { id: t.id, since })
  return { rows }
}
