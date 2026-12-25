// The rows of a result. sql.js draws the same when it sorts them.
import { cut } from 'api'
import { table } from 'ui'

const text = (v: string | null) => (v === null ? 'NULL' : v.length > 2000 ? cut(v.slice(0, 4001), 2000) : v)

export default ({ columns, rows }: { columns: { name: string }[]; rows: (string | null)[][] }) =>
  table({ id: 'rows', columns: columns.map((c) => c.name), rows: rows.map((row) => row.map(text)) })
