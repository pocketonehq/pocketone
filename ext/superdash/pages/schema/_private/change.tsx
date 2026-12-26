// One collection of the review: a row for each thing that changes.
import { badge, table } from 'ui'
import type { Change } from './review'

const tones = { Added: 'ok', Changed: 'info', Deleted: 'bad' } as const

export default ({ change }: { change: Change }) => <details class="change" open={change.kind === 'Changed'}>
  <summary>{badge(change.kind, tones[change.kind])} {change.was ? <><s>{change.was}</s> → </> : ''}<strong>{change.name}</strong> <small>{change.id}</small></summary>
  {table({
    columns: ['What', 'Old', 'New'],
    rows: change.rows.map((r) => [<>{r.label}{r.kind ? <> <strong>{r.kind.toLowerCase()}</strong></> : ''}</>, <pre>{r.old}</pre>, <pre>{r.now}</pre>]),
  })}
</details>
