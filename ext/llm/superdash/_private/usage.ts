// The ledger's calls (llm.ledger/v1) for the pages about them: periods, people and what a call used.
import { num } from 'api'

// A range starts on a UTC day. A year is drawn by month.
const day = (y: number, m: number, d: number) => new Date(Date.UTC(y, m, d))
export const periods = [
  { value: 'today', label: 'Today', since: (y: number, m: number, d: number) => day(y, m, d) },
  { value: '7d', label: 'Last 7 days', since: (y: number, m: number, d: number) => day(y, m, d - 6) },
  { value: '30d', label: 'Last 30 days', since: (y: number, m: number, d: number) => day(y, m, d - 29) },
  { value: 'month', label: 'This month', since: (y: number, m: number) => day(y, m, 1) },
  { value: '12m', label: 'Last 12 months', since: (y: number, m: number) => day(y, m - 11, 1), months: true },
]
export type Period = (typeof periods)[number]

export const since = (p: Period, now = new Date()) => p.since(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate())
export const dayKey = (d: Date) => d.toISOString().slice(0, 10)

const names = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
/** 2026-12-25 as Dec 25, 2026-12 as Dec 2026. */
export function dateText(key: string): string {
  const [y, m, d] = key.split('-').map(Number)
  return `${names[m - 1]} ${d ?? y}`
}

/** The period's days or months, those without calls included, oldest first. */
export function bars(days: any[], period: Period, amount: (row: any) => number): { label: string; value: number }[] {
  const width = period.months ? 7 : 10
  const sums: { [key: string]: number } = {}
  for (const row of days) sums[row.key.slice(0, width)] = (sums[row.key.slice(0, width)] ?? 0) + amount(row)
  const out = [], now = new Date()
  for (const d = since(period, now); d <= now; period.months ? d.setUTCMonth(d.getUTCMonth() + 1) : d.setUTCDate(d.getUTCDate() + 1)) {
    const key = dayKey(d).slice(0, width)
    out.push({ label: dateText(key), value: sums[key] ?? 0 })
  }
  return out
}

export const dollars = (row: { costMicroUSD: number }) => row.costMicroUSD / 1e6
export const used = (row: { input: number; output: number; seconds: number }) =>
  row.input || row.output ? `${num(row.input)} in, ${num(row.output)} out` : row.seconds ? `${num(Math.round(row.seconds))} seconds` : '–'

/** The record a call was for, when it was for one: user:<collection>/<id>. */
export function userOf(subject: string) {
  const m = /^user:([^/]+)\/(.+)$/.exec(subject)
  return m && { collection: m[1], id: m[2] }
}

/** What the users among subjects go by: email or name. One who's gone isn't in it. */
export function people(ctx: pages.Context, subjects: string[]): { [subject: string]: string } {
  const ids: { [collection: string]: string[] } = {}, out: { [subject: string]: string } = {}
  for (const s of new Set(subjects)) {
    const u = userOf(s)
    if (u) (ids[u.collection] ??= []).push(u.id)
  }
  const pb = ctx.pb()
  for (const [collection, wanted] of Object.entries(ids)) {
    try {
      for (const r of pb.collection(collection).getFullList({ filter: wanted.map((id) => pb.filter('id = {:id}', { id })).join(' || ') })) out[`user:${collection}/${r.id}`] = r.email || r.name || r.id
    } catch (e: any) {
      if (e.status !== 404) throw e // the collection is gone
    }
  }
  return out
}
