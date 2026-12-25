import { refused } from 'api'
import { list, running, type Backup } from './_private/backups'

export const load = (ctx: pages.Context) => {
  let rows: Backup[] = [], problem = ''
  try {
    rows = list(ctx)
  } catch (e) {
    problem = refused(e).problem // the S3 storage doesn't answer; its settings are still a click away
  }
  return { rows, problem, running: running(ctx) }
}
