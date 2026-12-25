// A collection's newest records, in a table.
const limit = 100

export const load = (ctx: pages.Context) => {
  const col = [...ctx.app.findAllCollections()].find((c) => c.name === ctx.params.name || c.id === ctx.params.name)
  if (!col) throw ctx.httpError(404)
  const view = col.type === 'view'

  const records: core.Record[] = arrayOf(new Record())
  const query = ctx.app.recordQuery(col).limit(limit)
  if (!view) query.orderBy('_rowid_ DESC') // a view has no rowid, and its query sets the order
  query.all(records)
  const total = ctx.app.countRecords(col)

  // password hashes and token keys are left out, which PocketBase's API gives to nobody either
  const columns = [...col.fields].filter((f) => f.type() !== 'password' && f.getName() !== 'tokenKey').map((f) => f.getName())
  const rows = [...records].map((r) => {
    const values = JSON.parse(JSON.stringify(r.ignoreEmailVisibility(true).unhide(...columns)))
    return columns.map((name) => cell(values[name]))
  })

  ctx.meta('title', col.name)
  return { parents: [{ label: 'Collections', href: '/_/collections/' }], name: col.name, view, auth: col.type === 'auth', columns, rows,
    count: count(rows.length, total, view) }
}

function count(shown: number, total: number, view: boolean) {
  if (total === 0) return 'No records'
  if (total === 1) return '1 record'
  if (shown >= total) return `${total} records`
  return `The ${view ? 'first' : 'newest'} ${shown} of ${total} records`
}

// cell is a value as text, cut to a length that fits a table.
function cell(v: any) {
  const s = v === null || v === undefined ? '' : Array.isArray(v) && v.every((x) => typeof x === 'string') ? v.join(', ') : typeof v === 'object' ? JSON.stringify(v) : String(v)
  const chars = [...s]
  return chars.length > 120 ? chars.slice(0, 120).join('') + '…' : s
}
