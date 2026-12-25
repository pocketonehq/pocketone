// Adds a SKU.
import { path, refusal, SKUS } from '../_private/billing'
import { crumbs, filled, typed } from '../_private/sku'

export default {
  load(ctx) {
    ctx.meta('title', 'New SKU')
    return { parents: crumbs, ...filled() }
  },
  post(ctx) {
    const { values, errors, record } = typed(ctx)
    const again = (problem: string, errors: any) => (ctx.res.status(400), { values, errors, problem })
    if (Object.keys(errors).length) return again("This wasn't added. Check the fields below.", errors)
    let id
    try {
      id = ctx.pb().collection(SKUS).create(record).id
    } catch (e) {
      const { problem, errors } = refusal(e)
      return again(problem, errors)
    }
    return ctx.res.redirect(path('billing', 'skus', id), { status: 303, flash: 'Added. Next, give it a price at each processor.' })
  },
} satisfies pages.Handlers
