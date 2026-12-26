// A table of items: subscriptions, orders and manual grants, each linked to its customer. names has the emails of the
// owners whose items have none (named, in owners.ts).
import { date } from 'api'
import { badge, link, muted, table } from 'ui'
import { customerHref, kinds, title, tone, words } from './billing'

export default ({ ctx, rows, names }: { ctx: pages.Context; rows: any[]; names: { [owner: string]: string } }) => table({
  columns: ['Customer', 'What', 'Status', { label: 'Renews or ends', nowrap: true }, { label: 'Changed', nowrap: true }],
  rows: rows.map((it) => [
    link(it.email || names[it.owner] || it.owner, customerHref(it.owner_collection, it.owner)),
    [it.sku, it.quantity > 1 ? ` × ${it.quantity}` : '', <span class="billing-more">{muted(kinds[it.kind], it.processor ? ' · ' + title(ctx, it.processor) : '')}</span>],
    badge(words(it.status), tone(it.status)),
    date(it.ends_at || it.renews_at).slice(0, 10),
    date(it.updated).slice(0, 16),
  ]),
})
