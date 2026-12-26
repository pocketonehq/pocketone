// Gives an account a SKU without a payment: a form, then what it will do, then the grant. Used for one customer, and for
// anyone who's in the collection that buys, found by email or id.
import { read, type Input } from 'inputs'
import { call, customerHref, grants, refusal, SKUS } from './billing'
import { crumbs, customer, type Customer } from './customer'
import { buyers } from './owners'

export default (anyone = false): pages.Handlers => ({
  load(ctx) {
    const c = anyone ? undefined : customer(ctx), collection = anyone ? buyers(ctx) : undefined
    if (anyone && !collection) throw ctx.httpError(404)
    const skus = ctx.pb().collection(SKUS).getFullList({ sort: 'sort,key' })
    const fields: Input[] = [
      ...(anyone ? [{ key: 'account', label: 'Account', type: 'text' as const, required: true, placeholder: 'someone@example.com', help: 'Their email or account id.' }] : []),
      { key: 'sku', label: 'SKU', type: 'select', required: true, options: [{ value: '', label: 'Choose…' }, ...skus.map((s: any) => ({ value: s.key, label: s.name || s.key }))] },
      { key: 'quantity', label: 'Quantity', type: 'number', min: 1, required: true },
      { key: 'note', label: 'Note', type: 'text', placeholder: 'Why (shown on the item)' },
    ]
    ctx.meta('title', 'Grant a SKU')
    const parents = crumbs(c)
    return { parents, back: parents.at(-1)!.href, c, collection, skus, fields, values: { account: '', sku: '', quantity: 1, note: '' }, errors: {} }
  },
  post(ctx) {
    const { collection, skus, fields } = ctx.data
    const { values, errors } = read(ctx, fields, ctx.data.values)
    const step = ctx.req.event.request.postFormValue('step')
    if (step === 'change') return { values }
    let c: Customer | undefined = ctx.data.c
    if (anyone) {
      const pb = ctx.pb(), found = values.account && pb.collection(collection).getList(1, 1, { filter: pb.filter('email={:q} || id={:q}', { q: values.account }), skipTotal: true }).items[0]
      if (found) c = customer(ctx, found.collectionId, found.id)
      else errors.account = 'No account has this email or id.'
    }
    const sku = skus.find((s: any) => s.key === values.sku)
    if (!sku) errors.sku = 'Choose a SKU.'
    if (!Number.isInteger(values.quantity) || values.quantity < 1) errors.quantity = 'This must be a whole number, 1 or more.'
    const again = (problem: string) => (ctx.res.status(400), { values, errors, problem })
    if (!c || Object.keys(errors).length) return again("This wasn't granted. Check the fields below.")
    if (step !== 'grant') return { values, sure: { who: c.name, name: sku.name || sku.key, gives: grants(sku.grants, values.quantity) } }
    try {
      call(ctx, 'grant', { ownerCollection: c.collection, owner: c.id, sku: values.sku, quantity: values.quantity, note: values.note })
    } catch (e) {
      return again(refusal(e).problem)
    }
    return ctx.res.redirect(customerHref(c.collection, c.id), { status: 303, flash: 'Granted.' })
  },
})
