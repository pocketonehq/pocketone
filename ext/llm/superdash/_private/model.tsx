// A model in the table of them. A component, not a partial: a page has a hundred.
import { label, prices, type Model } from './models'

export default (m: Model) => {
  const about = [m.reasoning && 'reasoning', ...(m.features ?? []), m.contextTokens && `${Math.round(m.contextTokens / 1024)}K context`].filter(Boolean).join(', ')
  const cost = prices(m)
  return <tr>
    <td><strong>{label(m)}</strong><br /><code>{m.id}</code>{m.size ? <><br />{m.size}</> : ''}</td>
    <td>{cost.length ? cost.map((p) => <div>{p.text} <span class="muted">{p.source}</span></div>) : <span class="muted">unknown</span>}</td>
    <td>{about ? <div class="muted">{about}</div> : ''}{m.languages?.length ? <div class="muted" title={m.languages.join(', ')}>{m.languages.length} language{m.languages.length === 1 ? '' : 's'}</div> : ''}{m.description ?? ''}</td>
  </tr>
}
