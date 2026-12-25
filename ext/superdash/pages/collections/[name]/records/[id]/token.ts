// Makes a token that signs in as an account, for testing or support.
import { collection, crumbs, href, label, record, recordHref, refusal } from '../../../_private/records'

export default {
  load(ctx) {
    const c = collection(ctx)
    if (!c.auth) throw ctx.httpError(404)
    const rec = record(ctx, c)
    const name = label(c, rec)
    ctx.meta('title', 'Sign-in token')
    return { parents: crumbs([c.name, href(c)], [name, recordHref(c, rec.id)]), c, rec, name, minutes: '60' }
  },
  post(ctx) {
    const { c, rec } = ctx.data
    const minutes = ctx.req.event.request.postFormValue('minutes')
    const duration = Math.round(Number(minutes) * 60)
    if (!(duration >= 1)) {
      ctx.res.status(400)
      return { minutes, problem: 'Enter how many minutes the token should last.' }
    }
    try {
      const url = `/api/collections/${encodeURIComponent(c.name)}/impersonate/${encodeURIComponent(rec.id)}`
      return { minutes, token: ctx.pb().send(url, { method: 'POST', body: { duration } }).token }
    } catch (e) {
      ctx.res.status(400)
      return { minutes, problem: refusal(e).message }
    }
  },
} satisfies pages.Handlers
