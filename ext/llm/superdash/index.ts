// What the app's model calls used and cost, from the ledger.
import { count } from 'api'
import { money, saved } from './_private/llm'
import { bars, dayKey, dollars, people, periods, since } from './_private/usage'

const shows = [{ value: 'cost', label: 'Dollars' }, { value: 'calls', label: 'Calls' }, { value: 'tokens', label: 'Tokens' }]
const groups = [{ value: 'model', label: 'Model' }, { value: 'kind', label: 'Kind' }, { value: 'subject', label: 'Person' }, { value: 'day', label: 'Day' }]
const statuses = [{ value: '', label: 'All calls' }, { value: 'ok', label: 'Answered' }, { value: 'refused', label: 'Refused' }]
const top = 100, perPage = 20

export const load = (ctx: pages.Context) => {
  const query = ctx.req.query()
  const pick = <T extends { value: string }>(options: T[], value: string, usual = options[0]): T => options.find((o) => o.value === value) ?? usual
  const period = pick(periods, query.period, periods[2]), show = pick(shows, query.show), by = pick(groups, query.by), status = pick(statuses, query.status)
  const choices = [
    { name: 'period', label: 'Period', options: periods, value: period.value }, { name: 'show', label: 'Chart', options: shows, value: show.value },
    { name: 'by', label: 'Group by', options: groups, value: by.value }, { name: 'status', label: 'Latest calls', options: statuses, value: status.value },
  ]
  const from = dayKey(since(period))
  const ledger = (op: string, more = {}) => ctx.pb().send('/api/_c/llm.ledger/v1/' + op, { query: { since: from, ...more } })

  const totals = ledger('spent')
  if (!totals.calls && !totals.refused) return { choices, totals, empty: true, providers: saved(ctx).providers.length }

  const listed = { '': totals.calls + totals.refused, ok: totals.calls, refused: totals.refused }[status.value]!
  const last = Math.max(1, Math.ceil(listed / perPage))
  const page = Math.min(last, Math.max(1, Math.floor(Number(query.page)) || 1))
  const { calls } = ledger('calls', { status: status.value, limit: perPage, offset: (page - 1) * perPage })
  const { rows } = ledger('summary', { by: by.value, limit: top })

  let chart
  if (period.value !== 'today') {
    const points = bars(ledger('summary', { by: 'day', limit: 1000 }).rows, period, (r) => (show.value === 'cost' ? dollars(r) : show.value === 'calls' ? r.calls : r.input + r.output))
    const text = (n: number) => (show.value === 'cost' ? money(n) : count(n, show.value === 'calls' ? 'call' : 'token'))
    chart = { title: `${show.label} by ${period.months ? 'month' : 'day'}`, points: points.map((p) => ({ ...p, text: text(p.value) })),
      none: points.some((p) => p.value) ? '' : show.value === 'cost' ? 'Nothing spent in this period.' : 'Nothing in this period.' }
  }
  return { choices, totals, chart, by, rows, top, calls, page, last, names: people(ctx, [...(by.value === 'subject' ? rows.map((r: any) => r.key) : []), ...calls.map((c: any) => c.subject)]) }
}
