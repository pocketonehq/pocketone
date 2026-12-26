// Asks every processor about the prices that sell a SKU: that each exists, is active and matches the SKU's kind.
import { call, find, path, refusal, SKUS } from '../../_private/billing'
import { crumbs } from '../../_private/sku'

export const load = (ctx: pages.Context) => {
  const sku = find(ctx, SKUS, ctx.params.id)
  ctx.meta('title', 'Prices')
  const page = { parents: [...crumbs, { label: sku.name || sku.key, href: path('billing', 'skus', sku.id) }], prices: [] }
  try {
    return { ...page, prices: call(ctx, 'check', { sku: sku.key }).prices }
  } catch (e) {
    return { ...page, failed: refusal(e).problem }
  }
}
