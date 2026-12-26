// Asks before deleting a SKU, then deletes it.
import { find, ITEMS, path, processors, refusal, SKUS } from '../../_private/billing'
import { crumbs } from '../../_private/sku'

export default {
  load(ctx) {
    const sku = find(ctx, SKUS, ctx.params.id)
    ctx.meta('title', 'Delete SKU')
    const back = path('billing', 'skus', sku.id)
    const having = ctx.pb().collection(ITEMS).getList(1, 1, { filter: ctx.pb().filter("sku={:key} && status!='ended' && status!='refunded'", { key: sku.key }), fields: 'id' }).totalItems
    return { parents: [...crumbs, { label: sku.name || sku.key, href: back }], back, sku, having, prices: processors(ctx).processors.some((p: any) => p.skuCollection) }
  },
  post(ctx) {
    const { sku } = ctx.data
    try {
      ctx.pb().collection(SKUS).delete(sku.id)
    } catch (e) {
      ctx.res.status(400)
      return { problem: refusal(e).problem }
    }
    return ctx.res.redirect('/_/billing/skus', { status: 303, flash: `Deleted ${sku.key}.` })
  },
} satisfies pages.Handlers
