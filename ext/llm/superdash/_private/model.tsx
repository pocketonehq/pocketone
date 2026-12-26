// A model in the table of them: its row's cells. The rest of what's known about it is on its own page (models/about).
import { cut } from 'api'
import { link, muted } from 'ui'
import { label, notes, prices, type Model } from './models'

export default (m: Model, kind: string) => {
  const [first, ...more] = prices(m), about = notes(m).join(', ') || cut(m.description ?? '', 90)
  return [
    <>{link(label(m), `/_/llm/models/about?kind=${encodeURIComponent(kind)}&id=${encodeURIComponent(m.id)}`, { 'data-panel': true })}<br />{muted(m.id)}</>,
    first ? <><span class="line">{first.text}</span>{[first.per, first.source === 'measured' && 'measured', more.length && `${more.length} more`].filter(Boolean).map((s, i) => <>{i ? ', ' : <br />}{muted(s)}</>)}</> : muted('Unknown'),
    about,
  ]
}
