// A model in the table of them: its row's cells.
import { badge, mono } from 'ui'
import { label, prices, type Model } from './models'

export default (m: Model) => {
  const about = [m.reasoning && 'reasoning', ...(m.features ?? []), m.contextTokens && `${Math.round(m.contextTokens / 1024)}K context`].filter(Boolean).join(', ')
  const cost = prices(m)
  return [
    <><strong>{label(m)}</strong><br />{mono(m.id)}{m.size ? <><br />{m.size}</> : ''}</>,
    cost.length ? cost.map((p) => <div>{p.text} <small>{p.source}</small></div>) : badge('unknown'),
    <>{about ? <div><small>{about}</small></div> : ''}{m.languages?.length ? <div title={m.languages.join(', ')}><small>{m.languages.length} language{m.languages.length === 1 ? '' : 's'}</small></div> : ''}{m.description ?? ''}</>,
  ]
}
