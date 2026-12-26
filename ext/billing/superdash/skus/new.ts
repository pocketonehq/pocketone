// Adds a SKU, with its price at each connected processor.
import { read } from 'inputs'
import { refusal, SKUS } from '../_private/billing'
import { shops, sell, wrong } from '../_private/shops'
import { crumbs, filled, typed } from '../_private/sku'

export default {
  load(ctx) {
    ctx.meta('title', 'New SKU')
    const at = shops(ctx).filter((s) => s.configured && s.field)
    const priceFields = at.map((s) => ({ key: 'price.' + s.name, label: `${s.title} ${s.label}`, type: 'text' as const, placeholder: s.placeholder }))
    return { parents: crumbs, at, priceFields, prices: {}, ...filled() }
  },
  post(ctx) {
    const { at, priceFields } = ctx.data
    const { values, errors, record } = typed(ctx)
    const { values: prices } = read(ctx, priceFields, {})
    const again = (problem: string, errors: any) => (ctx.res.status(400), { values, prices, errors, problem })
    const given = at.filter((s: any) => prices['price.' + s.name])
    for (const s of given) {
      const why = wrong(ctx, s, prices['price.' + s.name], record.key)
      if (why) errors['price.' + s.name] = why
    }
    if (Object.keys(errors).length) return again("This wasn't added. Check the fields below.", errors)
    try {
      ctx.pb().collection(SKUS).create(record)
    } catch (e) {
      const { problem, errors } = refusal(e)
      return again(problem, errors)
    }
    for (const s of given) sell(ctx, s, prices['price.' + s.name], record.key)
    return ctx.res.redirect('/_/billing/skus', { status: 303, flash: `Added ${record.key}.` })
  },
} satisfies pages.Handlers
