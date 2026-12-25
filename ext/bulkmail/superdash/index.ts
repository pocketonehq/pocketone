// The campaigns.
import { campaignHref, campaigns, no, pageOf, runs, total } from './_private/mail'

export default {
  load(ctx) {
    const page = pageOf(ctx)
    const { items, totalItems, totalPages } = ctx.pb().collection(campaigns).getList(page, 50, { sort: '-created', expand: 'topic' })
    for (const c of items) c.runs = total(ctx, runs, 'campaign = {:id}', { id: c.id })
    return { rows: items, total: totalItems, page, last: totalPages }
  },
  post(ctx) {
    try {
      const c = ctx.pb().collection(campaigns).create({ name: 'Untitled campaign', status: 'draft', audience: { collection: 'users', filter: 'verified = true', email_field: 'email' }, vars: {} })
      return ctx.res.redirect(campaignHref(c.id), 303)
    } catch (e) {
      return no(ctx, e)
    }
  },
} satisfies pages.Handlers
