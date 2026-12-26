// One customer, an auth record in any collection, and what can be done with their items.
import { date } from 'api'
import { ask, call, customerHref, settings, title, words } from './billing'

export type Customer = { collection: string; id: string; account: any; name: string; items: any[]; totals: { [name: string]: number }; sources: any[] }

export function customer(ctx: pages.Context, collection = ctx.params.collection, id = ctx.params.owner): Customer {
  let account: any = null
  try {
    account = ctx.pb().collection(collection).getOne(id)
  } catch (e: any) {
    if (e.status !== 404) throw e // a deleted account's items are still there
  }
  let items: any[], entitlements
  try {
    items = ask(ctx, 'items', { collection, owner: id }).items
    entitlements = ask(ctx, 'entitlements', { collection, owner: id })
  } catch (e: any) {
    throw e.status === 400 ? ctx.httpError(404) : e // no such collection
  }
  if (!account && !items.length) throw ctx.httpError(404)
  return { collection, id, account, name: account?.email || id, items, totals: entitlements.totals, sources: entitlements.sources }
}

export const crumbs = (c?: Customer) => [{ label: 'Customers', href: '/_/billing/customers' }, ...(c ? [{ label: c.name, href: customerHref(c.collection, c.id) }] : [])]

type About = { ctx: pages.Context; c: Customer; it: any; at: string } // at: the processor's title
type Action = {
  label: string
  danger?: boolean
  when: (it: any) => boolean
  says: (about: About) => string[] // what will happen
  run: (ctx: pages.Context, it: any, quantity: number) => string // what happened
}

const subscribed = (it: any) => it.kind === 'subscription' && it.status !== 'ended'
const cancelling = (it: any) => it.status === 'cancelling'
const sold = (it: any) => it.kind !== 'manual'
const day = (d: any) => (d ? `on ${date(d)} UTC` : '')

/** What an item gives its owner now, such as "instances 2". */
const gives = ({ c, it }: About) => c.sources.filter((s) => s.item === it.id).map((s) => `${s.name} ${s.amount}`).join(', ')
const loses = (about: About) => (gives(about) ? `${about.c.name} loses ${gives(about)} right away.` : `It gives ${about.c.name} nothing now.`)

const prorations: { [value: string]: string } = {
  now: 'The difference is charged or credited now.',
  next_period: 'The difference goes on the next invoice.',
  none: "The difference isn't charged. The new amount starts with the next period.",
}

export const actions: { [name: string]: Action } = {
  resume: {
    label: 'Resume',
    when: (it) => subscribed(it) && cancelling(it),
    says: ({ it, at }) => [`Undo the cancel. The subscription goes on, and ${at} charges for it again ${day(it.endsAt) || 'when the period ends'}.`],
    run: (ctx, it) => (call(ctx, 'resume', { item: it.id }), 'Resumed.'),
  },
  'cancel-later': {
    label: 'Cancel at period end',
    when: (it) => subscribed(it) && !cancelling(it),
    says: ({ c, it, at }) => [
      `${c.name} keeps this until the paid period ends${it.renewsAt ? ' ' + day(it.renewsAt) : ''}, and ${at} doesn't charge for it again.`,
      'You can resume it until then.',
    ],
    run: (ctx, it) => (call(ctx, 'cancel', { item: it.id, atPeriodEnd: true }), 'It ends with the paid period.'),
  },
  cancel: {
    label: 'Cancel now',
    danger: true,
    when: subscribed,
    says: (about) => [`${about.at} ends the subscription now and doesn't charge for it again. ${loses(about)}`, "It can't be resumed. This doesn't ask for a refund."],
    run: (ctx, it) => (call(ctx, 'cancel', { item: it.id, atPeriodEnd: false }), 'Cancelled.'),
  },
  quantity: {
    label: 'Change quantity',
    when: subscribed,
    says: ({ ctx, it, at }) => [`The quantity is ${it.quantity} now. ${at} bills for the new one, and what it gives changes with it. ${prorations[settings(ctx)?.proration] ?? ''}`],
    run: (ctx, it, quantity) => (call(ctx, 'quantity', { item: it.id, quantity }), `The quantity is ${quantity}.`),
  },
  sync: {
    label: 'Sync',
    when: sold,
    says: ({ c, it, at }) => [`Read this ${it.kind} from ${at} again and save what it says. If its status or quantity is different there, what ${c.name} has changes with it. Nothing is charged.`],
    run: (ctx, it) => {
      const now = call(ctx, 'sync', { item: it.id })
      return `Synced: ${words(now.status)}, quantity ${now.quantity}.`
    },
  },
  refund: {
    label: 'Refund',
    danger: true,
    when: (it) => sold(it) && it.status !== 'refunded',
    says: ({ it, at }) => [
      it.kind === 'subscription'
        ? `Ask ${at} to refund the latest payment in full. This doesn't cancel the subscription.`
        : `Ask ${at} to refund this order in full.`,
      `A refund can't be undone. ${at} may have to approve it first. The item changes when ${at} tells the app about it.`,
    ],
    run: (ctx, it) => (call(ctx, 'refund', { item: it.id }).status === 'done' ? 'Refunded.' : 'Refund pending: the processor has to approve it.'),
  },
  revoke: {
    label: 'Revoke',
    danger: true,
    when: (it) => !sold(it) && it.active,
    says: (about) => [`End this grant now. ${loses(about)}`],
    run: (ctx, it) => (call(ctx, 'revoke', { item: it.id }), 'Revoked.'),
  },
}

/** An item's actions, as links to the page that asks first. */
export const offered = (c: Customer, it: any) => Object.entries(actions).filter(([, a]) => a.when(it))
  .map(([name, a]) => ({ label: a.label, danger: a.danger, href: `${customerHref(c.collection, c.id, name)}?item=${encodeURIComponent(it.id)}` }))
export const processor = (ctx: pages.Context, it: any) => (it.processor ? title(ctx, it.processor) : '')
