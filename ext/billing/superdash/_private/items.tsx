// A table of items: subscriptions, orders and manual grants, each linked to its customer.
import { date } from 'api'
import { badge, link, mono, muted, table } from 'ui'
import { customerHref, tone, words } from './billing'

export default ({ rows, none = 'No items.' }: { rows: any[]; none?: string }) => table({
  columns: ['Customer', { label: 'SKU', nowrap: true }, 'Kind', 'Status', { label: 'Quantity', numeric: true }, 'Processor', { label: 'Renews / ends', nowrap: true }, { label: 'Updated', nowrap: true }],
  rows: rows.map((it) => [
    link(it.email || it.owner, customerHref(it.owner_collection, it.owner)),
    mono(it.sku),
    it.kind,
    badge(words(it.status), tone(it.status)),
    it.quantity || 1,
    it.processor || muted('manual'),
    date(it.ends_at || it.renews_at).slice(0, 16),
    date(it.updated).slice(0, 16),
  ]),
  empty: none,
})
