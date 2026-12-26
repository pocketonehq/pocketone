// Asks before a campaign is canceled, saying who won't get it.
import { step } from '../../_private/campaign'
import { campaignHref, done, no, op, reach, runs } from '../../_private/mail'

export default {
  load(ctx) {
    const page = step(ctx, 'Cancel campaign'), { c } = page
    const waiting = ctx.pb().collection(runs).getFullList({ filter: ctx.pb().filter("campaign = {:id} && started_at = '' && (status = 'scheduled' || status = 'paused')", { id: c.id }), sort: 'n' })[0]
    const can = ['sending', 'scheduled', 'paused'].includes(c.status)
    // the queue holds everyone a started run still has to mail; one that hasn't started has no queue yet
    return { ...page, waiting, can, r: can && !c.queued ? reach(ctx, c.id) : null, problem: can ? '' : `A ${c.status} campaign can't be canceled.` }
  },
  post(ctx) {
    const { c, can } = ctx.data
    if (!can) return ctx.res.status(400), {}
    try {
      op(ctx, 'cancel', { campaign: c.id })
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, campaignHref(c.id, 'runs'), 'Canceled.')
  },
} satisfies pages.Handlers
