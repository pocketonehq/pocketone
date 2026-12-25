// What the app sells. prices.js checks each SKU's prices at the processors once the page is open.
import { processors, SKUS } from './_private/billing'

export const load = (ctx: pages.Context) => ({
  skus: ctx.pb().collection(SKUS).getFullList({ sort: 'sort,key' }),
  prices: processors(ctx).processors.filter((p: any) => p.skuCollection),
})
