// Gives a SKU the price that new checkouts use, at one processor.
import { find, path, SKUS } from '../../_private/billing'
import { sell, shops, wrong } from '../../_private/shops'
import { crumbs } from '../../_private/sku'

export default {
  load(ctx) {
    const sku = find(ctx, SKUS, ctx.params.id)
    const at = shops(ctx).filter((s) => s.field)
    if (!at.length) throw ctx.httpError(404)
    ctx.meta('title', 'Add a price')
    const back = path('billing', 'skus', sku.id)
    return { parents: [...crumbs, { label: sku.name || sku.key, href: back }], back, sku, at, processor: (at.find((s) => s.configured) ?? at[0]).name, price: '' }
  },
  post(ctx) {
    const { at, sku, back } = ctx.data
    const processor = ctx.req.event.request.postFormValue('processor'), price = ctx.req.event.request.postFormValue('price').trim()
    const shop = at.find((s: any) => s.name === processor) ?? at[0]
    const why = price ? wrong(ctx, shop, price, sku.key) : 'Type the id it has at the processor.'
    if (why) {
      ctx.res.status(400)
      return { processor: shop.name, price, problem: "This wasn't added. Check the fields below.", wrong: why }
    }
    sell(ctx, shop, price, sku.key)
    return ctx.res.redirect(back, { status: 303, flash: 'Added the price.' })
  },
} satisfies pages.Handlers
