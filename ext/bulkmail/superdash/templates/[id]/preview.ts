// A mail template as someone would get it, and a test send of it.
import { refused } from 'api'
import { done, ext } from '../../_private/mail'
import { about, act, template } from '../../_private/template'

export default {
  load(ctx) {
    const page = template(ctx, 'preview')
    const collections = ctx.pb().collections.getFullList({ sort: 'name' }).filter((c: any) => !c.name.startsWith('_') && c.type !== 'view').map((c: any) => c.name)
    const more = { ...page, collections, collection: 'users', who: '', to: '', mine: ctx.auth!.email() }
    if (ctx.req.method === 'POST') return more
    try {
      return { ...more, message: ext(ctx, 'templates/preview', { template: page.t.id }) }
    } catch (e) {
      return { ...more, problem: refused(e).problem }
    }
  },
  post(ctx) {
    const acted = act(ctx)
    if (acted) return acted
    const { t, mine } = ctx.data, who = about(ctx), sent = ctx.req.event.request, to = sent.postFormValue('to').trim()
    try {
      if (sent.postFormValue('action') === 'test') {
        ext(ctx, 'templates/test', { template: t.id, about: who.about, to })
        return done(ctx, ctx.req.url.pathname, `Test sent to ${to || mine}.`)
      }
      return { ...who, to, message: ext(ctx, 'templates/preview', { template: t.id, about: who.about }) }
    } catch (e) {
      ctx.res.status(400)
      return { ...who, to, problem: refused(e).problem }
    }
  },
} satisfies pages.Handlers
