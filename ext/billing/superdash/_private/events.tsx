// A table of webhook events.
import { cut, date } from 'api'
import { badge, link, table } from 'ui'
import { path } from './billing'

export default ({ rows, none }: { rows: any[]; none: string }) => table({
  columns: [{ label: 'When', nowrap: true }, 'Processor', 'Type', 'About', 'Result', { label: 'Customer', end: true }],
  rows: rows.map((e) => [
    link(date(e.created), path('billing', 'events', e.id)),
    e.processor,
    e.type || e.kind,
    e.about,
    e.error ? [badge('Error', 'bad'), ' ', cut(e.error)] : cut(e.result),
    e.item ? link('Open', path('billing', 'items', e.item)) : '',
  ]),
  empty: none,
})
