// The last 24 hours' requests and errors on the home page.
import { count, num } from 'api'
import { muted } from 'ui'

const hour = 3600e3, most = 20000
const key = (t: number) => new Date(t).toISOString().slice(0, 13).replace('T', ' ') + ':00:00'
const minute = (t: number) => encodeURIComponent(new Date(t).toISOString().slice(0, 16))

// Someone else's mistake, such as an address that isn't there or a wrong password, is logged as an error too. These are
// the app's own.
const failed = 'level >= 8 && (data.type != "request" || data.status >= 500)'

type Hour = { hour: string; requests: number; fine: number; errors: number; read: number }

/**
 * Totals by hour, without superusers' requests, as on the Logs page. The hour has an index, and only the newest entries
 * are read, so the page doesn't wait for all of a busy app's.
 */
function totals(ctx: pages.Context, from: number): Hour[] {
  const rows = arrayOf(new DynamicModel({ hour: '', requests: 0, fine: 0, errors: 0, read: 0 }))
  const created = "strftime('%Y-%m-%d %H:00:00', [[created]])"
  ctx.app.auxDB().newQuery(`
    SELECT hour, SUM(theirs AND request) AS requests, SUM(theirs AND request AND NOT bad) AS fine, SUM(theirs AND bad) AS errors, COUNT(*) AS read FROM (
      SELECT hour, theirs, request, level >= 8 AND (NOT request OR status >= 500) AS bad FROM (
        SELECT ${created} AS hour, [[level]] AS level,
          json_extract([[data]], '$.auth') IS NOT '_superusers' AS theirs,
          json_extract([[data]], '$.type') IS 'request' AS request,
          COALESCE(json_extract([[data]], '$.status'), 0) AS status
        FROM {{_logs}} WHERE ${created} >= {:from} ORDER BY ${created} DESC LIMIT ${most}
      )
    ) GROUP BY hour ORDER BY hour`).bind({ from: key(from) }).all(rows)
  return [...rows].map(({ hour, requests, fine, errors, read }: any) => ({ hour, requests, fine, errors, read }))
}

const swatch = (kind: string) => <svg viewBox="0 0 9 9" aria-hidden="true"><rect class={kind} width="9" height="9" rx="2" /></svg>

export default (ctx: pages.Context): superdash.HomeCard[] | undefined => {
  const { maxDays, minLevel } = ctx.app.settings().logs
  if (!maxDays) return // nothing is logged
  const start = Date.now() - (Date.now() % hour) - 23 * hour
  const rows = totals(ctx, start)
  const sum = (what: 'requests' | 'errors' | 'read') => rows.reduce((n, r) => n + r[what], 0)
  const requests = sum('requests'), errors = sum('errors'), max = Math.max(...rows.map((r) => r.fine + r.errors), 1)
  const said = (requests: number, errors: number) => [minLevel > 0 ? '' : count(requests, 'request'), count(errors, 'error')].filter(Boolean).join(', ') // requests are logged at level 0
  const bars = Array.from({ length: 24 }, (_, i) => {
    const t = start + i * hour, r = rows.find((r) => r.hour === key(t)) ?? { requests: 0, fine: 0, errors: 0 }
    const tall = (n: number) => (n ? Math.max(3, (n / max) * 84) : 0)
    return { t, name: key(t).slice(0, 16), text: said(r.requests, r.errors), any: r.fine + r.errors > 0, fine: tall(r.fine), bad: tall(r.errors) }
  })
  const title = 'Requests and errors by hour'
  const chart = <>
    <svg class="day" viewBox="0 0 960 90" preserveAspectRatio="none" role="group" aria-label={title}>{bars.map((b, i) => {
      const bar = <g><title>{b.name}: {b.text}</title><rect class="hit" x={i * 40} width="40" height="90" /><rect class="bad" x={i * 40 + 4} y={90 - b.bad} width="32" height={b.bad} /><rect class="ok" x={i * 40 + 4} y={90 - b.bad - (b.bad && b.fine ? 2 : 0) - b.fine} width="32" height={b.fine} /></g>
      return b.any ? <a href={`/_/logs/?from=${minute(b.t)}&to=${minute(b.t + hour - 60e3)}`} aria-label={`${b.name}: ${b.text}`}>{bar}</a> : bar
    })}</svg>
    <p class="ends"><span>{bars[0].name} UTC</span><span>now</span></p>
  </>
  const about = sum('read') === most ? muted(`Of the newest ${num(most)} log entries.`) : ''
  const out: superdash.HomeCard[] = [{
    title: 'Last 24 hours', path: '', order: 10, wide: true,
    content: requests || errors
      ? <><p class="key">{minLevel > 0 ? '' : <span>{swatch('ok')}<strong>{num(requests)}</strong> {requests === 1 ? 'request' : 'requests'}</span>}<span>{swatch('bad')}<strong>{num(errors)}</strong> {errors === 1 ? 'error' : 'errors'}</span>{about}</p>{chart}</>
      : muted(minLevel > 0 ? 'No errors.' : 'No requests.'),
  }]
  if (errors) {
    out.push({ todo: true, title: `Look at ${count(errors, 'error')}`, path: `?from=${minute(start)}&q=${encodeURIComponent(failed)}`, order: 0, content: 'From the last 24 hours.' })
  }
  return out
}
