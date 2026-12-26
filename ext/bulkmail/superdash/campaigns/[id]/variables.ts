// The variables are on the message's page.
import { campaignHref } from '../../_private/mail'

export default {
  get: (ctx) => ctx.res.redirect(campaignHref(ctx.params.id) + '#variables'),
} satisfies pages.Handlers
