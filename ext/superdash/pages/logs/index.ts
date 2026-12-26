import { count, link, refused } from 'api'
import { all, search, type Log } from './_private/logs'

const perPage = 50, hour = 3600e3, day = 24 * hour
type Stat = { date: string; total: number }

const time = (s: string) => Date.parse(s.slice(0, 16).replace(' ', 'T') + ':00Z')
const minute = (t: number) => new Date(t).toISOString().slice(0, 16)
const isMinute = (s = '') => /^\d{4}-\d\d-\d\dT\d\d:\d\d$/.test(s) && !isNaN(time(s))
// both ends count: to 10:59 is up to the end of that minute
const between = (from: string, to: string) =>
  [from && `created>="${from.replace('T', ' ')}:00.000Z"`, to && `created<="${to.replace('T', ' ')}:59.999Z"`].filter(Boolean).join('&&')
const sum = (stats: Stat[]) => stats.reduce((n, s) => n + s.total, 0)

/**
 * A bar for every hour, empty ones too, or for every day when there are many. Each leads to its own time. The bars go
 * from the first log to the last, or over all of the time that was asked for, unless that's over a year.
 */
function points(ctx: pages.Context, stats: Stat[], from: string, to: string, marked: (t: number) => boolean) {
  const first = stats.length ? time(stats[0].date) : NaN, last = stats.length ? time(stats.at(-1)!.date) : NaN
  let start = from ? time(from) : first, end = to ? time(to) : last
  if (end - start > 366 * day) [start, end] = [first, last]
  if (!(start <= end)) return []
  const step = end - start < 8 * day ? hour : day
  const floor = (t: number) => t - (t % step), totals: { [t: number]: number } = {}
  for (const s of stats) totals[floor(time(s.date))] = (totals[floor(time(s.date))] ?? 0) + s.total
  const out = []
  for (let t = floor(start); t <= end; t += step) {
    const value = totals[t] ?? 0, span = { from: minute(t), to: minute(t + step - 60e3) }
    out.push({
      label: minute(t).replace('T', ' ').slice(0, step === day ? 10 : 16), value, text: count(value, 'log'), ...span, in: marked(t),
      href: value ? link(ctx, { ...span, page: '', until: '' }) : undefined,
    })
  }
  return out
}

export const load = (ctx: pages.Context) => {
  ctx.req.event.set('__skipSuccessActivityLogger', true) // reading the logs doesn't add to them, as with the logs API
  const query = ctx.req.query()
  const q = (query.q ?? '').trim(), level = /^-?\d+$/.test(query.level) ? query.level : '', page = Math.max(1, Math.floor(Number(query.page)) || 1)
  const from = isMinute(query.from) ? query.from : '', to = isMinute(query.to) ? query.to : ''
  // whether superusers' requests are shown is remembered
  if (query.superusers) ctx.res.cookie('pb_superdash_logs', query.superusers === '1' ? '1' : '0', { path: '/_/logs', maxAge: 365 * 24 * 3600 })
  const superusers = (query.superusers ?? ctx.req.cookie('pb_superdash_logs')) === '1'

  const logs = ctx.pb().logs
  const wanted = all(superusers ? '' : "data.auth!='_superusers'", level && `level>=${level}`, search(ctx, q))
  const range = between(from, to)
  // a chart of one hour would be a single bar, so that shows its day, with the hour marked
  const width = from && to ? time(to) - time(from) + 60e3 : 0, short = width > 0 && width <= hour
  const [chartFrom, chartTo] = short ? [from.slice(0, 11) + '00:00', to.slice(0, 11) + '23:59'] : [from, to]
  // the same length of time, right before or after this one
  const move = (by: number) => link(ctx, { from: minute(time(from) + by), to: minute(time(to) + by), page: '', until: '' })
  const show = { q, level, superusers, from, to, page, rows: [] as Log[], total: 0, off: ctx.app.settings().logs.maxDays === 0, points: [] as any[], older: '',
    before: width > 0 ? move(-width) : '', after: width > 0 && time(to) < Date.now() ? move(width) : '' }
  try {
    const stats: Stat[] = logs.getStats({ filter: all(wanted, between(chartFrom, chartTo)) })
    show.points = points(ctx, stats, chartFrom, chartTo, (t) => short && t + hour > time(from) && t <= time(to))
    show.total = sum(!short ? stats : logs.getStats({ filter: all(wanted, range) }))
    // the older pages stop at the newest entry of the first one, so new entries don't push the rest along
    const until = query.until ? ctx.pb().filter('created<={:until}', { until: query.until }) : ''
    show.rows = logs.getList(page, perPage, { skipTotal: 1, sort: '-@rowid', filter: all(wanted, range, until) }).items
    if (show.rows.length === perPage) show.older = link(ctx, { page: page + 1, until: query.until || show.rows[0].created })
  } catch (e: any) {
    if (e.status !== 400 || !q) throw e
    ctx.res.status(400)
    return { ...show, problem: "That search isn't a filter PocketBase understands. " + refused(e).problem }
  }
  return show
}
