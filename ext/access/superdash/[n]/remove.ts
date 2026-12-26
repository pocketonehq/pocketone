// Asks before removing one of the app's own rows, then does.
import { meanwhile } from 'api'
import { crumbs, home, line, mine, save } from '../_private/policy'

export default {
  load(ctx) {
    const { row, was } = mine(ctx)
    ctx.meta('title', 'Remove permission')
    return { parents: crumbs, line: line(row), was, problem: '' }
  },
  post(ctx) {
    const { n, own, was } = mine(ctx)
    if (ctx.req.event.request.postFormValue('was') !== was) return (ctx.res.status(400), { problem: meanwhile })
    const problem = save(ctx, { rows: own.toSpliced(n - 1, 1).join('\n') })
    return problem ? { problem } : ctx.res.redirect(home, { status: 303, flash: 'Removed the permission.' })
  },
} satisfies pages.Handlers
