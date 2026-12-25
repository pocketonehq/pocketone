import settings from 'settings'
import { date, refused } from 'api'

const { load, post } = settings('ses')
const api = '/api/_ext/ses/'

export default {
  load(ctx) {
    const { steps, endpoint, verified } = ctx.pb().send(api + 'setup', {})
    return { ...load(ctx), steps, endpoint, verified: date(verified) }
  },
  post(ctx) {
    const form = ctx.req.event.request
    const step = form.postFormValue('step') // a button of the checklist, not the settings
    if (!step) return post(ctx)
    try {
      if (step === 'test') ctx.pb().send(api + 'test', { method: 'POST' })
      else ctx.pb().send(api + 'tick', { method: 'POST', body: { step, done: form.postFormValue('done') === 'true' } })
    } catch (e: any) {
      ctx.res.status(400)
      return { setupProblem: refused(e).problem }
    }
    return ctx.res.redirect(ctx.req.url.pathname + '#setup', { status: 303 })
  },
} satisfies pages.Handlers
