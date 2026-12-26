// Asks before a campaign starts, saying how many people it reaches.
import { count, date, meanwhile } from 'api'
import { step } from '../../_private/campaign'
import { campaignHref, done, no, op, reach } from '../../_private/mail'

export default {
  load(ctx) {
    const page = step(ctx, 'Send')
    const r = reach(ctx, page.c.id), ready = ['draft', 'done', 'paused'].includes(page.c.status)
    return { ...page, r, was: page.c.updated, problem: ready ? r.problem : `A ${page.c.status} campaign can't be started.` }
  },
  post(ctx) {
    const { c, r, was, problem } = ctx.data
    const again = (problem: string) => (ctx.res.status(400), { problem })
    if (problem) return again(problem)
    if (ctx.req.event.request.postFormValue('was') !== was) return again(meanwhile.replace(/ Save.*/, ' Check it, then send it.'))
    try {
      op(ctx, 'start', { campaign: c.id })
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, campaignHref(c.id, 'runs'), r.at ? `Scheduled for ${date(r.at).slice(0, 16)} UTC.` : `Sending to ${count(r.count, 'person', 'people')}.`)
  },
} satisfies pages.Handlers
