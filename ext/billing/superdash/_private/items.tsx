// A table of items: subscriptions, orders and manual grants, each linked to its customer.
import { date } from 'api'
import { bad, customerHref, words } from './billing'

export default ({ rows, none = 'No items.' }: { rows: any[]; none?: string }) => rows.length === 0 ? <p class="muted">{none}</p> : (
  <div class="scroll"><table>
    <thead><tr>{['Customer', 'SKU', 'Kind', 'Status', 'Quantity', 'Processor', 'Renews / ends', 'Updated'].map((h) => <th scope="col">{h}</th>)}</tr></thead>
    <tbody>{rows.map((it) => (
      <tr>
        <td><a href={customerHref(it.owner_collection, it.owner)}>{it.email || it.owner}</a></td>
        <td>{it.sku}</td>
        <td>{it.kind}</td>
        <td>{bad(it.status) ? <span class="wrong">{words(it.status)}</span> : words(it.status)}</td>
        <td>{it.quantity || 1}</td>
        <td>{it.processor || <span class="muted">manual</span>}</td>
        <td>{date(it.ends_at || it.renews_at)}</td>
        <td>{date(it.updated)}</td>
      </tr>
    ))}</tbody>
  </table></div>
)
