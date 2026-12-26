import { date, refused } from 'api'
import { next, words } from '../crons/_private/cron'
import { automatic, list, running, type Backup } from './_private/backups'

/** When backups are made by themselves, as one line. */
function schedule(ctx: pages.Context, rows: Backup[]) {
  const { cron } = ctx.app.settings().backups, last = rows.find(automatic)
  const at = cron && next(cron)
  return { on: !!cron, words: cron && words(cron), next: at && date(at.toISOString()).slice(0, 16), last: last && date(last.modified).slice(0, 16) }
}

export const load = (ctx: pages.Context) => {
  let rows: Backup[] = [], problem = ''
  try {
    rows = list(ctx)
  } catch (e) {
    problem = refused(e).problem // the S3 storage doesn't answer; its settings are still a click away
  }
  return { rows, problem, schedule: schedule(ctx, rows), running: running(ctx) }
}
