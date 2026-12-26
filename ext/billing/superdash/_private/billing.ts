// What the Billing pages share: calls to billing/v1, addresses, and money, grants and statuses as text.
import { refused } from 'api'

export const ITEMS = '_billing_items'
export const SKUS = '_billing_skus'
export const EVENTS = '_billing_events'

const api = '/api/_c/billing/v1/'
export const ask = (ctx: pages.Context, op: string, query: any = {}) => ctx.pb().send(api + op, { query })
export const call = (ctx: pages.Context, op: string, body: any) => ctx.pb().send(api + op, { method: 'POST', body })

/** Why something was refused. A payment processor's answer comes as a 5xx with a code. */
export function refusal(e: any): { problem: string; errors: { [path: string]: string } } {
  return e.status > 500 && typeof e.response?.code === 'string' ? { problem: e.response.message, errors: {} } : refused(e)
}

/** The installed payment processors, and which one takes checkouts. */
export const processors = (ctx: pages.Context) => (ctx.data.procs ??= ask(ctx, 'processors'))
/** A processor's title without what it says in brackets: "Stripe (Managed Payments)" is Stripe. */
export const short = (p: any): string => (p.title || p.name).replace(/ \(.*\)$/, '')
/** What to call a processor: its name when it isn't installed any more. */
export function title(ctx: pages.Context, name: string): string {
  const p = processors(ctx).processors.find((p: any) => p.name === name)
  return p ? short(p) : name
}

/** Billing's own settings, or undefined in an app without ext/settings. */
export function settings(ctx: pages.Context): any {
  try {
    return ctx.pb().send('/api/_c/settings/v1/get', { query: { extension: 'billing' } }).values
  } catch (e: any) {
    if (e.status === 404) return undefined
    throw e
  }
}

/** A record, or a 404. */
export function find(ctx: pages.Context, collection: string, id: string) {
  try {
    return ctx.pb().collection(collection).getOne(id)
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}

export const path = (...parts: string[]) => ['/_', ...parts.map(encodeURIComponent)].join('/')
export const customerHref = (collection: string, owner: string, ...more: string[]) => path('billing', 'customers', collection, owner, ...more)

export const statuses = ['active', 'trialing', 'past_due', 'unpaid', 'paused', 'cancelling', 'ended', 'paid', 'partially_refunded', 'refunded', 'disputed']
/** What a kind of item, or of SKU, is called. */
export const kinds: { [kind: string]: string } = { subscription: 'Subscription', order: 'One-time purchase', manual: 'Granted by hand' }
export const words = (status: string) => status.replace(/_/g, ' ')
/** Statuses someone may have to do something about. */
export const bad = (status: string) => ['past_due', 'unpaid', 'disputed'].includes(status)

/** The color of a status's badge. */
export const tone = (status: string): 'ok' | 'bad' | 'warn' | 'info' | undefined =>
  bad(status) ? 'bad' : ['active', 'paid'].includes(status) ? 'ok' : status === 'trialing' ? 'info' : ['cancelling', 'paused', 'partially_refunded'].includes(status) ? 'warn' : undefined

/** { instances: 2, seats: 5 } as "instances 2, seats 5", for a number of units. */
export const grants = (g: { [name: string]: number } | null, units = 1) =>
  Object.entries(g ?? {}).map(([name, n]) => `${name} ${typeof n === 'number' ? n * units : JSON.stringify(n)}`).join(', ')

/** An amount in minor units: 999 usd as 9.99 USD. */
export function money(amount: number, currency = ''): string {
  const whole = /^(bif|clp|djf|gnf|jpy|kmf|krw|mga|pyg|rwf|vnd|vuv|xaf|xof|xpf)$/i.test(currency) // no cents
  return `${whole ? amount : (amount / 100).toFixed(2)} ${currency.toUpperCase()}`
}
