// Changes one of the app's own rows.
import { meanwhile } from 'api'
import { crumbs, home, mine, save } from '../_private/policy'
import { check, form, plain, read } from '../_private/form'

export default {
  load(ctx) {
    const { row, was } = mine(ctx)
    ctx.meta('title', 'Permission')
    return { parents: crumbs, was, ...form(ctx, row) }
  },
  post(ctx) {
    const { form, errors, line } = read(ctx)
    const again = (more: any) => (ctx.res.status(400), { form, ...more })
    if (Object.keys(errors).length) return again({ errors, problem: check })
    const { n, own, was } = mine(ctx)
    if (ctx.req.event.request.postFormValue('was') !== was) return again({ problem: meanwhile })
    const problem = save(ctx, { rows: own.with(n - 1, line).join('\n') })
    return problem ? again({ problem: plain(problem, n) }) : ctx.res.redirect(home, { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
