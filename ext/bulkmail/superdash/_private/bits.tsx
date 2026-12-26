// Small pieces of the Mail pages.
import { count, date, num } from 'api'
import { badge as say, icon, muted, stat, stats } from 'ui'

const states: { [status: string]: [string, ('ok' | 'bad' | 'warn' | 'info')?] } = {
  draft: ['Draft'], scheduled: ['Scheduled', 'info'], sending: ['Sending', 'info'], paused: ['Paused', 'warn'], done: ['Sent', 'ok'], canceled: ['Canceled'],
  active: ['Active', 'ok'], queued: ['Waiting', 'info'], held: ['On hold', 'warn'], sent: ['Sent', 'ok'], skipped: ['Skipped'], failed: ['Failed', 'bad'],
}
export const stateName = (status: string): string => states[status || 'draft'][0]
export const badge = (status: string) => say(...states[status || 'draft'])

/** A time to the minute. */
export const minute = (d: any): string => date(d).slice(0, 16) + ' UTC'

const sofar = (c: any) => {
  const past = c.sent + c.skipped + c.failed
  return { past, all: past + c.queued }
}

export const bar = (c: any) => {
  const { past, all } = sofar(c)
  return <>{all ? <progress value={past} max={all} aria-label="Progress"></progress> : ''}</>
}

/** How many got a campaign or a run, for a table: nothing before it starts, and what went otherwise below it. */
export const got = (c: any) => {
  const { all } = sofar(c)
  if (!all) return ''
  const rest = [c.skipped && `${num(c.skipped)} skipped`, c.failed && `${num(c.failed)} failed`].filter(Boolean).join(', ')
  return <>{num(c.sent)}{c.queued ? muted(` of ${num(all)}`) : ''}{c.status === 'sending' ? bar(c) : c.queued || !rest ? '' : <><br />{muted(rest)}</>}</>
}

/** The numbers of a campaign or a run, side by side. */
export const numbers = (c: any, note?: any) => {
  const { past, all } = sofar(c)
  return stats(
    stat('Sent', num(c.sent), c.queued ? `${Math.round((past / all) * 100)}% done` : note),
    c.queued ? stat('Waiting', num(c.queued)) : '',
    stat('Skipped', num(c.skipped)),
    stat('Failed', num(c.failed)),
  )
}

const periods: [number, string][] = [[0, "Don't repeat"], [1, 'Every day'], [3, 'Every 3 days'], [7, 'Every week'], [14, 'Every 2 weeks'], [21, 'Every 3 weeks'], [30, 'Every 30 days']]
export const repeats = periods.map(([days, label]) => ({ value: String(days), label }))
export const every = (days: number): string => periods.find(([d]) => d === days)?.[1] ?? `Every ${count(days, 'day')}`

/** When a campaign went out or will, and how often. */
export const when = (c: any) => {
  const at = c.status === 'scheduled' ? 'Goes out ' + minute(c.scheduled_at)
    : c.status === 'done' ? 'Finished ' + minute(c.finished_at)
    : c.started_at ? 'Started ' + minute(c.started_at)
    : 'Edited ' + minute(c.updated)
  return <>{at}{c.repeat_days ? <><br />{muted(every(c.repeat_days), c.runs > 1 ? `, sent ${num(c.runs)} times` : '')}</> : ''}</>
}

/** What mail is about: its topic, or that it's an account notice. */
export const about = (c: any): string => (c.transactional ? 'Account notice' : c.expand?.topic?.name ?? 'No topic')

/** The name of a step that's complete, for a draft's tabs. */
export const complete = (name: string) => <span class="step-done">{icon('check', 'Complete:')} {name}</span>
