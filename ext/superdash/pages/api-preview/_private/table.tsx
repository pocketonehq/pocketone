// A table of parameters.
import type { Param } from './params'

export type Params = { kind: string; rows: (Param | string)[] } // a string is a heading for the rows after it

export default ({ kind, rows }: Params) => <div class="scroll"><table>
  <thead><tr><th scope="col">{kind}</th><th scope="col">Type</th><th scope="col">Description</th></tr></thead>
  <tbody>{rows.map((p) => typeof p === 'string' ? <tr><th scope="colgroup" colspan="3">{p}</th></tr> : <tr>
    <td><code>{p.name}</code>{p.required !== undefined && <span class="muted"> ({p.required ? 'required' : 'optional'})</span>}</td>
    <td>{p.type}</td>
    <td>{p.about}</td>
  </tr>)}</tbody>
</table></div>
