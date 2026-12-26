// A SKU's prices at the payment processors. Each processor keeps them in a collection of its own (paymentsv1.SKUTable):
// the SKU, the processor's id of the price, and whether new checkouts use it.
import { processors, short } from './billing'

export type Shop = {
  name: string
  title: string
  configured: boolean
  collection: string
  /** The field with the processor's id. Without one, the collection is of the processor's own making and is only linked to. */
  field?: string
  /** What the id is called, such as "price id", and what one looks like. */
  label: string
  placeholder?: string
}

/** The processors that keep prices in a collection. */
export const shops = (ctx: pages.Context): Shop[] => (ctx.data.shops ??= processors(ctx).processors.filter((p: any) => p.skuCollection).map((p: any): Shop => {
  const { fields } = ctx.pb().collections.getOne(p.skuCollection)
  const named = (name: string) => fields.some((f: any) => f.name === name)
  const price = named('sku') && named('sells') ? fields.find((f: any) => f.type === 'text' && f.required && !['id', 'sku'].includes(f.name)) : undefined
  return { name: p.name, title: short(p), configured: p.configured, collection: p.skuCollection, field: price?.name, label: (price?.name ?? 'price_id').replace(/_/g, ' '), placeholder: /\((\w+_\.\.\.)\)/.exec(price?.help)?.[1] }
}))

/** Why a processor's id can't be a new price of a SKU, or undefined when it can. */
export function wrong(ctx: pages.Context, shop: Shop, id: string, sku: string): string | undefined {
  if (id.length > 200) return "This is too long to be one of its ids."
  const found = ctx.pb().collection(shop.collection).getList(1, 1, { filter: ctx.pb().filter(`${shop.field}={:id}`, { id }), skipTotal: true }).items[0]
  if (found && found.sku !== sku) return `This is a price of ${found.sku} already.`
}

/** Makes id the price that new checkouts of a SKU use. Its other prices stay for the renewals of who has them. */
export function sell(ctx: pages.Context, shop: Shop, id: string, sku: string) {
  ctx.app.runInTransaction((tx: any) => {
    // the old one first: only one price of a SKU may sell
    for (const r of [...tx.findRecordsByFilter(shop.collection, `sku={:sku} && sells=true && ${shop.field}!={:id}`, '', 0, 0, { sku, id })]) {
      r.set('sells', false)
      tx.save(r)
    }
    const r = tx.findRecordsByFilter(shop.collection, `${shop.field}={:id}`, '', 1, 0, { id })[0] ?? new Record(tx.findCollectionByNameOrId(shop.collection))
    r.load({ sku, [shop.field!]: id, sells: true })
    tx.save(r)
  })
}
