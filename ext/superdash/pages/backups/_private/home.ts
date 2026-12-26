// The last backup on the home page, or that none are made.
import { count, date, size } from 'api'
import { stat, stats } from 'ui'

/** Whether the database's history is kept in the app's own bucket (ext/litestream), which is a backup too. */
function recorded(ctx: pages.Context): boolean {
  // asking an app without it would put an error in its logs
  if (![...ctx.req.event.get('superdash').folders].some((f: string) => f.startsWith('litestream/'))) return false
  return ctx.pb().send('/api/_c/settings/v1/get', { query: { extension: 'litestream' } }).values.enabled
}

/** The newest backup on the server's disk. Those kept elsewhere aren't looked up: the home page doesn't wait for a network. */
function newest(ctx: pages.Context) {
  let found: { at: string; size: number } | undefined
  try {
    for (const f of $os.readDir(ctx.app.dataDir() + '/backups')) {
      if (f.isDir() || !f.name().endsWith('.zip')) continue
      const info = f.info(), at = new Date(info.modTime().unixMilli()).toISOString()
      if (!found || at > found.at) found = { at, size: info.size() }
    }
  } catch {} // no folder until the first backup
  return found
}

function ago(at: string): string {
  const hours = Math.floor((Date.now() - Date.parse(at)) / 3600e3)
  return hours < 1 ? 'Just now' : hours < 48 ? count(hours, 'hour') + ' ago' : count(Math.floor(hours / 24), 'day') + ' ago'
}

export default (ctx: pages.Context): superdash.HomeCard[] => {
  const { cron, s3 } = ctx.app.settings().backups
  const last = s3.enabled ? undefined : newest(ctx)
  const out: superdash.HomeCard[] = []
  if (!cron && !recorded(ctx)) out.push({ todo: true, title: 'Schedule backups', path: 'settings', order: 30, content: 'None are made automatically.' })
  if (last) out.push({ title: 'Last backup', path: '', order: 80, content: stats(stat('Made', ago(last.at), `${date(last.at).slice(0, 16)} UTC, ${size(last.size)}`)) })
  return out
}
