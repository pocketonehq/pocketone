// Small pieces of the Mail pages.
import { count, date, num } from 'api'
import { badge as say, muted, stat, stats } from 'ui'

const tones: { [status: string]: 'ok' | 'bad' | 'warn' | 'info' } = {
  sending: 'info', scheduled: 'info', active: 'ok', done: 'ok', sent: 'ok', paused: 'warn', held: 'warn', failed: 'bad',
}
export const badge = (status: string) => say(status, tones[status])

const sofar = (c: any) => {
  const past = c.sent + c.skipped + c.failed
  return { past, all: past + c.queued }
}

/** How far a campaign or a run is. */
export const progress = (c: any) => {
  const { past, all } = sofar(c)
  return <>{num(c.sent)} sent, {num(c.queued)} queued, {num(c.skipped)} skipped, {num(c.failed)} failed{all ? ` (${Math.round((past / all) * 100)}%)` : ''}</>
}

export const bar = (c: any) => {
  const { past, all } = sofar(c)
  return <>{all ? <progress value={past} max={all} aria-label="Progress"></progress> : ''}</>
}

/** A campaign's or a run's status and its numbers, side by side. note goes under the status. */
export const numbers = (c: any, note?: any) => {
  const { past, all } = sofar(c)
  return stats(
    stat('Status', badge(c.status || 'draft'), note),
    stat('Sent', num(c.sent), all ? `${Math.round((past / all) * 100)}% done` : undefined),
    stat('Queued', num(c.queued)),
    stat('Skipped', num(c.skipped)),
    stat('Failed', num(c.failed)),
  )
}

const periods: [number, string][] = [[0, "Don't repeat"], [1, 'Every day'], [3, 'Every 3 days'], [7, 'Every week'], [14, 'Every 2 weeks'], [21, 'Every 3 weeks'], [30, 'Every 30 days']]
export const repeats = periods.map(([days, label]) => ({ value: String(days), label }))
export const every = (days: number): string => periods.find(([d]) => d === days)?.[1] ?? `Every ${count(days, 'day')}`

/** How a campaign sends: once or every so often, and when next. */
const often = (c: any) => (c.repeat_days ? every(c.repeat_days) : 'Once')
const next = (c: any) => (c.status === 'scheduled' ? `, next ${date(c.scheduled_at).slice(0, 16)} UTC` : '')
export const schedule = (c: any) => <>{often(c)}{next(c) ? muted(next(c)) : ''}</>
export const when = (c: any) => often(c) + next(c)

/** What mail is about: its topic, or that it has none. */
export const about = (c: any): string => (c.transactional ? 'Transactional' : c.expand?.topic?.name ?? 'None')
export const topic = (c: any) => <>{c.transactional ? muted('Transactional') : c.expand?.topic?.name ?? muted('None')}</>
