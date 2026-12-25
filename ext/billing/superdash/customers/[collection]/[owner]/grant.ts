// Gives a customer a SKU without a payment: a form, then what it will do, then the grant.
import { call, grants, refusal, SKUS } from '../../../_private/billing'
import { crumbs, customer } from '../../../_private/customer'
import { read, type Input } from 'inputs'

export default {
  load(ctx) {
    const c = customer(ctx)
    const skus = ctx.pb().collection(SKUS).getFullList({ sort: 'sort,key' })
    const fields: Input[] = [
      { key: 'sku', label: 'SKU', type: 'select', required: true, options: [{ value: '', label: 'Choose…' }, ...skus.map((s: any) => ({ value: s.key, label: s.name || s.key }))] },
      { key: 'quantity', label: 'Quantity', type: 'number', min: 1, required: true },
      { key: 'note', label: 'Note', type: 'text', placeholder: 'Why (shown on the item)' },
    ]
    ctx.meta('title', 'Grant a SKU')
    const parents = crumbs(c)
    return { parents, back: parents[1].href, c, skus, fields, values: { sku: '', quantity: 1, note: '' }, errors: {} }
  },
  post(ctx) {
    const { c, skus, fields, back } = ctx.data
    const { values, errors } = read(ctx, fields, ctx.data.values)
    const step = ctx.req.event.request.postFormValue('step')
    if (step === 'change') return { values }
    const sku = skus.find((s: any) => s.key === values.sku)
    if (!sku) errors.sku = 'Choose a SKU.'
    if (!Number.isInteger(values.quantity) || values.quantity < 1) errors.quantity = 'This must be a whole number, 1 or more.'
    const again = (problem: string) => (ctx.res.status(400), { values, errors, problem })
    if (Object.keys(errors).length) return again("This wasn't granted. Check the fields below.")
    if (step !== 'grant') return { values, sure: { name: sku.name || sku.key, gives: grants(sku.grants, values.quantity) } }
    try {
      call(ctx, 'grant', { ownerCollection: c.collection, owner: c.id, ...values })
    } catch (e) {
      return again(refusal(e).problem)
    }
    return ctx.res.redirect(back, { status: 303, flash: 'Granted.' })
  },
} satisfies pages.Handlers
