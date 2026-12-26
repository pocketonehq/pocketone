// Changes a SKU, and shows its prices.
import { meanwhile } from 'api'
import { find, refusal, SKUS } from '../_private/billing'
import { shops } from '../_private/shops'
import { crumbs, filled, typed } from '../_private/sku'

export default {
  load(ctx) {
    const sku = find(ctx, SKUS, ctx.params.id)
    ctx.meta('title', sku.name || sku.key)
    return { parents: crumbs, sku, shops: shops(ctx), ...filled(sku) }
  },
  post(ctx) {
    const { values, errors, record } = typed(ctx)
    const again = (problem: string, errors: any = {}) => (ctx.res.status(400), { values, errors, problem })
    if (Object.keys(errors).length) return again("This wasn't saved. Check the fields below.", errors)
    if (ctx.req.event.request.postFormValue('was') !== ctx.data.was) return again(meanwhile)
    try {
      ctx.pb().collection(SKUS).update(ctx.data.sku.id, record)
    } catch (e) {
      const { problem, errors } = refusal(e)
      return again(problem, errors)
    }
    return ctx.res.redirect('/_/billing/skus', { status: 303, flash: `Saved ${record.key}.` })
  },
} satisfies pages.Handlers
