// One collection of the review: a row for each thing that changes.
import type { Change } from './review'

export default ({ change }: { change: Change }) => <details class="change" open={change.kind !== 'Added'}>
  <summary>{change.kind}: {change.was ? <><s>{change.was}</s> → </> : ''}<strong>{change.name}</strong> <small class="muted">{change.id}</small></summary>
  <div class="scroll"><table>
    <thead><tr><th scope="col">What</th><th scope="col">Old</th><th scope="col">New</th></tr></thead>
    <tbody>{change.rows.map((r) => <tr><th scope="row">{r.label}{r.kind ? <> <strong>{r.kind.toLowerCase()}</strong></> : ''}</th>
      <td><pre>{r.old}</pre></td><td><pre>{r.now}</pre></td></tr>)}</tbody>
  </table></div>
</details>
