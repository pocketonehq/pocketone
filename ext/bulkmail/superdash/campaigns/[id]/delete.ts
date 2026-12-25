// Asks before a campaign is deleted, with everything it sent.
import { step } from '../../_private/campaign'
import { campaigns, campaignsCrumb, done, no, runs, sends, total } from '../../_private/mail'

export default {
  load(ctx) {
    const page = step(ctx, 'Delete campaign'), id = page.c.id
    return { ...page, runs: total(ctx, runs, 'campaign = {:id}', { id }), sends: total(ctx, sends, 'campaign = {:id}', { id }), problem: page.c.status === 'sending' ? "It's sending. Pause or cancel it to delete it." : '' }
  },
  post(ctx) {
    if (ctx.data.problem) return ctx.res.status(400), {}
    try {
      ctx.pb().collection(campaigns).delete(ctx.data.c.id)
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, campaignsCrumb.href, `Deleted ${ctx.data.c.name}.`)
  },
} satisfies pages.Handlers
