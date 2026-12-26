// What the app sells. prices.js checks each SKU's prices at the processors once the page is open.
import { SKUS } from './_private/billing'
import { shops } from './_private/shops'

export const load = (ctx: pages.Context) => ({ skus: ctx.pb().collection(SKUS).getFullList({ sort: 'sort,key' }), shops: shops(ctx) })
