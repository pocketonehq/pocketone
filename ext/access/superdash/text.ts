// The app's own rows as text, one per line.
import { meanwhile, print } from 'api'
import { crumbs, home, policy, save } from './_private/policy'

export default {
  load(ctx) {
    const { rows, values } = policy(ctx)
    ctx.meta('title', 'Your permissions as text')
    return { parents: crumbs, field: rows, text: values.rows, was: print(values.rows), problem: '' }
  },
  post(ctx) {
    const sent = ctx.req.event.request, text = sent.postFormValue('rows').replace(/\r\n?/g, '\n')
    if (sent.postFormValue('was') !== ctx.data.was) return (ctx.res.status(400), { text, problem: meanwhile })
    const problem = save(ctx, { rows: text })
    return problem ? { text, problem } : ctx.res.redirect(home, { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
