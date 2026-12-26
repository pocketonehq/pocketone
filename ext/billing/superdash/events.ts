// What the payment processors told the app, newest first.
import { EVENTS, processors, short } from './_private/billing'

export const load = (ctx: pages.Context) => {
  const pb = ctx.pb()
  const query = ctx.req.query()
  const { processor = '' } = query, errors = query.errors === 'on', q = (query.q ?? '').trim()
  const filter = [errors && "error!=''", processor && pb.filter('processor={:processor}', { processor }), q && pb.filter('(type~{:q} || kind~{:q} || about~{:q} || event_id={:q} || result~{:q} || error~{:q})', { q })].filter(Boolean).join(' && ')
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)
  const events = pb.collection(EVENTS)
  const found = events.getList(page, 100, { sort: '-created', filter })
  const count = (filter: string) => events.getList(1, 1, { filter, fields: 'id' }).totalItems
  const any = found.totalItems > 0 || count('') > 0
  const at = '/_/billing/events'
  return {
    errors, processor, q, any, rows: found.items, page, last: found.totalPages,
    options: processors(ctx).processors.map((p: any) => ({ value: p.name, label: short(p) })),
    tabs: any ? [{ label: 'All', href: at, current: !errors }, { label: `Errors (${count("error!=''")})`, href: at + '?errors=on', current: errors }] : undefined,
  }
}
