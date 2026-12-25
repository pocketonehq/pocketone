// Asks before a mail template is deleted.
import { done, no, templates, templatesCrumb, templateSends, total } from '../../_private/mail'
import { step } from '../../_private/template'

export default {
  load(ctx) {
    const page = step(ctx, 'Delete mail template'), id = page.t.id
    const count = (more = '') => total(ctx, templateSends, 'template = {:id}' + more, { id })
    return { ...page, sends: count(), waiting: count(" && (status = 'held' || status = 'queued')") }
  },
  post(ctx) {
    try {
      ctx.pb().collection(templates).delete(ctx.data.t.id)
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, templatesCrumb.href, `Deleted ${ctx.data.t.name}.`)
  },
} satisfies pages.Handlers
