// What the app's model calls used and cost, from the ledger.
import { count, num } from 'api'
import { money, saved } from './_private/llm'
import { bars, dayKey, dollars, people, periods, since } from './_private/usage'

const shows = [{ value: 'cost', label: 'Dollars' }, { value: 'calls', label: 'Calls' }, { value: 'tokens', label: 'Tokens' }]
const groups = [{ value: 'model', label: 'Model' }, { value: 'kind', label: 'Kind' }, { value: 'subject', label: 'Person' }, { value: 'day', label: 'Day' }]
const statuses = [{ value: '', label: 'All' }, { value: 'ok', label: 'Answered' }, { value: 'refused', label: 'Refused' }]
const top = 100, first = 8, perPage = 20 // first is how many rows aren't behind "more"

// 1234567 as 1.2M: a total is read at a glance, and the chart's bars have every digit
const short = (n: number) => (n >= 1e6 ? `${(n / 1e6).toFixed(1)}M` : n >= 1e4 ? `${Math.round(n / 1e3)}K` : num(n))

export const load = (ctx: pages.Context) => {
  const query = ctx.req.query()
  const pick = <T extends { value: string }>(options: T[], value: string, usual = options[0]): T => options.find((o) => o.value === value) ?? usual
  const period = pick(periods, query.period, periods[2]), show = pick(shows, query.show), by = pick(groups, query.by), status = pick(statuses, query.status)
  const from = dayKey(since(period))
  const ask = (op: string, q = {}) => ctx.pb().send('/api/_c/llm.ledger/v1/' + op, { query: q })
  const ledger = (op: string, more = {}) => ask(op, { since: from, ...more })

  const totals = ledger('spent'), choices = { periods: { options: periods, value: period.value } }
  if (!totals.calls && !totals.refused) {
    const ever = ask('calls', { limit: 1 }).calls.length > 0
    return { ...choices, totals, empty: true, start: ever ? '' : saved(ctx).providers.length ? 'call' : 'provider' }
  }

  const listed = { '': totals.calls + totals.refused, ok: totals.calls, refused: totals.refused }[status.value]!
  const last = Math.max(1, Math.ceil(listed / perPage))
  const page = Math.min(last, Math.max(1, Math.floor(Number(query.page)) || 1))
  const { calls } = ledger('calls', { status: status.value, limit: perPage, offset: (page - 1) * perPage })
  const { rows } = ledger('summary', { by: by.value, limit: top })

  let chart
  if (period.value !== 'today') {
    const points = bars(ledger('summary', { by: 'day', limit: 1000 }).rows, period, (r) => (show.value === 'cost' ? dollars(r) : show.value === 'calls' ? r.calls : r.input + r.output))
    const text = (n: number) => (show.value === 'cost' ? money(n) : count(n, show.value === 'calls' ? 'call' : 'token'))
    chart = { title: `${show.label} by ${period.months ? 'month' : 'day'} (UTC)`, points: points.map((p) => ({ ...p, text: text(p.value) })),
      none: points.some((p) => p.value) ? '' : show.value === 'cost' ? 'Nothing spent in this period.' : 'Nothing in this period.' }
  }
  const numbers = [
    { value: 'cost', label: 'Spent', text: money(dollars(totals)) },
    { value: 'calls', label: 'Calls', text: num(totals.calls), note: totals.refused ? `${num(totals.refused)} refused` : '' },
    { value: 'tokens', label: 'Tokens', text: short(totals.input + totals.output) },
  ]
  return { ...choices, totals, numbers, show: show.value, chart, by, groups, statuses: { options: statuses, value: status.value }, rows, first, top, calls, page, last,
    names: people(ctx, [...(by.value === 'subject' ? rows.map((r: any) => r.key) : []), ...calls.map((c: any) => c.subject)]) }
}
