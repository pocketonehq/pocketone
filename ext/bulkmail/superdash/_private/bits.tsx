// Small pieces of the Mail pages.
import { count, date, num } from 'api'

export const badge = (status: string) => <span class={'badge ' + status}>{status}</span>

/** How far a campaign or a run is. */
export const progress = (c: any) => {
  const past = c.sent + c.skipped + c.failed, all = past + c.queued
  return <>{num(c.sent)} sent, {num(c.queued)} queued, {num(c.skipped)} skipped, {num(c.failed)} failed{all ? ` (${Math.round((past / all) * 100)}%)` : ''}</>
}

export const bar = (c: any) => {
  const past = c.sent + c.skipped + c.failed, all = past + c.queued
  return <>{all ? <progress value={past} max={all} aria-label="Progress"></progress> : ''}</>
}

const periods: [number, string][] = [[0, "Don't repeat"], [1, 'Every day'], [3, 'Every 3 days'], [7, 'Every week'], [14, 'Every 2 weeks'], [21, 'Every 3 weeks'], [30, 'Every 30 days']]
export const repeats = periods.map(([days, label]) => ({ value: String(days), label }))
export const every = (days: number): string => periods.find(([d]) => d === days)?.[1] ?? `Every ${count(days, 'day')}`

/** How a campaign sends: once or every so often, and when next. */
export const schedule = (c: any) => <>{c.repeat_days ? every(c.repeat_days) : 'Once'}{c.status === 'scheduled' ? <span class="muted">, next {date(c.scheduled_at).slice(0, 16)} UTC</span> : ''}</>

export const topic = (c: any) => <>{c.transactional ? <span class="muted">Transactional</span> : c.expand?.topic?.name ?? <span class="muted">None</span>}</>
