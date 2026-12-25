// Asks before a send that's waiting is canceled.
import { done, ext, no, record, templateHref, templateSends } from '../../../_private/mail'
import { step } from '../../../_private/template'

export default {
  load(ctx) {
    const send = record(ctx, templateSends, ctx.params.send)
    if (send.template !== ctx.params.id) throw ctx.httpError(404)
    const { t, parents } = step(ctx, 'Cancel a send')
    return { t, send, parents: [...parents, { label: 'Sends', href: templateHref(t.id, 'sends') }] }
  },
  post(ctx) {
    const { t, send } = ctx.data
    try {
      ext(ctx, 'templates/cancel', { send: send.id })
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, templateHref(t.id, 'sends'), `Canceled the send to ${send.email}.`)
  },
} satisfies pages.Handlers
