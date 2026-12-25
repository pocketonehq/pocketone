// A document in a bucket's table. model is the app's embedding model; withSource names the source it came from.
import { count, size } from 'api'
import { documentHref, documentState } from 'buckets'
import State from 'state'

export default ({ d, model, withSource }: { d: any; model: string; withSource: boolean }) => (
  <tr>
    <td><a href={documentHref(d)}>{d.name}</a></td>
    {withSource ? <td>{d.source}</td> : null}
    <td class="line">{count(d.chunks, 'chunk')}</td>
    <td class="line">{size(d.size)}</td>
    <td><State {...documentState(d, model)} /></td>
  </tr>
)
