// The parameters of a call: a table, or several when the rows have headings.
import * as ui from 'ui'
import type { Param } from './params'

export type Params = { kind: string; rows: (Param | string)[] } // a string is a heading for the rows after it

export default ({ kind, rows }: Params) => {
  const parts: { heading?: string; rows: Param[] }[] = []
  for (const r of rows) {
    if (typeof r === 'string') parts.push({ heading: r, rows: [] })
    else (parts.at(-1) ?? parts[parts.push({ rows: [] }) - 1]).rows.push(r)
  }
  return <>{parts.map((part) => <>
    {part.heading ? <h3>{part.heading}</h3> : ''}
    {ui.table({
      columns: [kind, 'Type', 'Description'],
      rows: part.rows.map((p) => [
        <>{ui.mono(p.name)}{p.required === undefined ? '' : <> {ui.muted(p.required ? '(required)' : '(optional)')}</>}</>,
        p.type, p.about,
      ]),
    })}
  </>)}</>
}
