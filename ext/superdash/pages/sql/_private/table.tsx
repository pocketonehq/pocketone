// The rows of a result. sql.js draws the same when it sorts them.
import { cut } from 'api'

const text = (v: string | null) => (v === null ? 'NULL' : v.length > 2000 ? cut(v.slice(0, 4001), 2000) : v)

export default ({ columns, rows }: { columns: { name: string }[]; rows: (string | null)[][] }) => <table>
  <thead><tr>{columns.map((c) => <th scope="col">{c.name}</th>)}</tr></thead>
  <tbody>{rows.map((row) => <tr>{row.map((v) => <td>{text(v)}</td>)}</tr>)}</tbody>
</table>
