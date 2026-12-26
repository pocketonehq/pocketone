// What it takes before anyone can buy.
import { processors, short, SKUS } from './billing'

export type Step = { done: boolean; title: string; text: string; label?: string; href?: string; panel?: boolean }

/** The steps in order, done or not. */
export function steps(ctx: pages.Context): Step[] {
  const pb = ctx.pb(), { checkout, processors: all } = processors(ctx)
  const has = (collection: string) => pb.collection(collection).getList(1, 1, { fields: 'id', skipTotal: true }).items.length > 0
  const ready = all.filter((p: any) => p.configured), taking = all.find((p: any) => p.name === checkout)
  const names = all.map(short), sells = has(SKUS)
  const list: Step[] = [{
    done: ready.length > 0,
    title: 'Connect a payment processor',
    ...(all.length
      ? { text: all.length > 1 ? `It takes the payments. One of ${names.slice(0, -1).join(', ')} and ${names.at(-1)} is enough.` : `${names[0]} takes the payments.`, label: 'Connect one', href: '/_/billing/settings' }
      : { text: "Add a processor extension (Stripe, Paddle or Creem) to this app's build. Until then you can still grant SKUs by hand." }),
  }]
  if (all.length > 1) list.push({ done: !!taking?.configured, title: 'Choose which one takes checkouts', text: 'More than one is installed, so the app needs to know where to send buyers.', ...(ready.length ? { label: 'Choose', href: '/_/billing/settings' } : {}) })
  if (all.length === 1) Object.assign(list[0], { label: 'Connect ' + names[0], href: all[0].setupUrl || '/_/billing/settings' })
  const at = taking ?? ready[0], priced = !at?.skuCollection || has(at.skuCollection)
  list.push(sells && !priced
    ? { done: false, title: 'Give your SKU a price', text: `Add the price ${short(at)} charges for it.`, label: 'Open SKUs', href: '/_/billing/skus' }
    : { done: sells, title: 'Add something to sell', text: 'A SKU says what it gives the buyer and what it costs.', label: 'New SKU', href: '/_/billing/skus/new', panel: true })
  return list
}
