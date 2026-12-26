// A document in a bucket's table: its row's cells. model is the app's embedding model; withSource names the source it
// came from.
import { num, size } from 'api'
import { documentHref, documentState } from 'buckets'
import State from 'state'
import { link } from 'ui'

export default ({ d, model, withSource }: { d: any; model: string; withSource: boolean }) => [
  link(d.name, documentHref(d), { 'data-panel': 'wide' }),
  ...(withSource ? [d.source] : []),
  num(d.chunks),
  size(d.size),
  <State {...documentState(d, model)} />,
]
