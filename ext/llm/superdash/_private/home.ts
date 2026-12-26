// What the app's model calls cost this month, on the home page. Nothing while there are none.
import { count } from 'api'
import { stat, stats } from 'ui'
import { money } from './llm'
import { dollars } from './usage'

export default (ctx: pages.Context): superdash.HomeCard | undefined => {
  const spent = ctx.pb().send('/api/_c/llm.ledger/v1/spent', { query: { window: 'month' } })
  if (!spent.calls && !spent.refused) return
  const calls = count(spent.calls, 'call') + (spent.refused ? `, ${count(spent.refused, 'refused', 'refused')}` : '')
  return { title: 'AI', path: '', order: 60, content: stats(stat('Spent this month', money(dollars(spent)), calls)) }
}
