// The database's recorded history (litestream/v1), in whole seconds, UTC.
import { date } from 'api'

const api = '/api/_c/litestream/v1'
export const home = '/_/litestream/'

export const status = (ctx: pages.Context) => ctx.pb().send(api, {})
export const restore = (ctx: pages.Context, at: Date) => ctx.pb().send(api + '/restore', { method: 'POST', body: { at: at.toISOString() } })

/** A moment to read: 2026-12-25 14:03:07 UTC. */
export const when = (t: string | Date) => date(new Date(t).toISOString()) + ' UTC'
/** A moment as a datetime-local input has it, and back. A browser leaves out seconds that are 00. */
export const input = (t: Date) => t.toISOString().slice(0, 19)
export function parse(s = ''): Date | undefined {
  const t = new Date(s + 'Z')
  return /^\d{4}-\d\d-\d\dT\d\d:\d\d(:\d\d)?$/.test(s) && !isNaN(+t) ? t : undefined
}
