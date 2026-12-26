// A campaign's message as its first recipient would get it, and a test send of it.
import { refused } from 'api'
import { step } from '../../_private/campaign'
import { campaigns, done, no, op } from '../../_private/mail'

export default {
  load(ctx) {
    const page = step(ctx, 'Preview')
    const more = { ...page, to: page.c.test_to, mine: ctx.auth!.email() }
    try {
      return { ...more, message: op(ctx, 'preview', { campaign: page.c.id }) }
    } catch (e) {
      return { ...more, problem: refused(e).problem }
    }
  },
  post(ctx) {
    const { c, mine } = ctx.data, locked = c.status === 'sending' || c.status === 'canceled', to = ctx.req.event.request.postFormValue('to').trim()
    try {
      if (!locked && to !== c.test_to) ctx.pb().collection(campaigns).update(c.id, { test_to: to })
      op(ctx, 'test', { campaign: c.id, to: to || mine })
    } catch (e) {
      return { ...no(ctx, e), to }
    }
    return done(ctx, ctx.req.url.pathname, `Test sent to ${to || mine}.`)
  },
} satisfies pages.Handlers
