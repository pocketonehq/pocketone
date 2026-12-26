// Adds a permission: a row at the end of the app's own.
import { crumbs, home, policy, save } from './_private/policy'
import { check, form, plain, read } from './_private/form'

export default {
  load(ctx) {
    ctx.meta('title', 'Add permission')
    return { parents: crumbs, ...form(ctx) }
  },
  post(ctx) {
    const { form, errors, line } = read(ctx)
    if (Object.keys(errors).length) return (ctx.res.status(400), { form, errors, problem: check })
    const { own } = policy(ctx)
    const problem = save(ctx, { rows: [...own, line].join('\n') })
    return problem ? { form, problem: plain(problem, own.length + 1) } : ctx.res.redirect(home, { status: 303, flash: 'Added the permission.' })
  },
} satisfies pages.Handlers
