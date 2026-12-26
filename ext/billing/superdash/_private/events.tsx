// A table of webhook events. The first cell opens one in a panel.
import { cut, date } from 'api'
import { badge, link, muted, table } from 'ui'
import { path, title } from './billing'

export default ({ ctx, rows }: { ctx: pages.Context; rows: any[] }) => table({
  columns: [{ label: 'When', nowrap: true }, 'Event', 'Result'],
  rows: rows.map((e) => [
    link(date(e.created), path('billing', 'events', e.id), { 'data-panel': true }),
    [e.type || e.kind, <span class="billing-more">{muted(title(ctx, e.processor), e.about ? ' · ' + e.about : '')}</span>],
    e.error ? [badge('Error', 'bad'), ' ', cut(e.error)] : cut(e.result),
  ]),
})
