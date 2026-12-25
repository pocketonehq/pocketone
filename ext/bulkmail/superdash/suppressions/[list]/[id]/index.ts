// One address on a list.
import { save, shown, type Form } from '../../../_private/form'
import { inputs, listHref, row, type List } from '../../../_private/lists'
import { done } from '../../../_private/mail'

const form = (list: List, r: any): Form => ({
  collection: list.collection,
  record: r,
  values: (r) => ({ email: r.email, [list.field]: r[list.field] }),
  fields: (ctx) => inputs(ctx, list),
  body: (_, typed) => typed,
})

export default {
  load(ctx) {
    const page = row(ctx)
    ctx.meta('title', page.r.email)
    return { ...page, ...shown(ctx, form(page.list, page.r)) }
  },
  post: (ctx) => save(ctx, form(ctx.data.list, ctx.data.r)) ?? done(ctx, listHref(ctx.data.list), 'Saved.'),
} satisfies pages.Handlers
