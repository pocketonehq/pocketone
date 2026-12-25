// A table of webhook events.
import { cut, date } from 'api'
import { path } from './billing'

export default ({ rows, none }: { rows: any[]; none: string }) => rows.length === 0 ? <p class="muted">{none}</p> : (
  <div class="scroll"><table>
    <thead><tr>{['When', 'Processor', 'Type', 'About', 'Result', 'Customer'].map((h) => <th scope="col">{h}</th>)}</tr></thead>
    <tbody>{rows.map((e) => (
      <tr>
        <td class="line"><a href={path('billing', 'events', e.id)}>{date(e.created)}</a></td>
        <td>{e.processor}</td>
        <td>{e.type || e.kind}</td>
        <td>{e.about}</td>
        <td>{e.error ? <span class="wrong">{cut(e.error)}</span> : cut(e.result)}</td>
        <td>{e.item ? <a href={path('billing', 'items', e.item)}>Open</a> : ''}</td>
      </tr>
    ))}</tbody>
  </table></div>
)
