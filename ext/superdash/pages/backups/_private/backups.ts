// What the backup pages share.

export type Backup = { key: string; size: number; modified: string }

export const home = '/_/backups/'
export const parents = [{ label: 'Backups', href: home }]
/** The address of a page about one backup, such as delete. */
export const href = (page: string, name: string) => `${home}${page}?name=${encodeURIComponent(name)}`

/** Every backup, the newest first. */
export const list = (ctx: pages.Context): Backup[] =>
  ctx.pb().backups.getFullList().sort((a: Backup, b: Backup) => (a.modified < b.modified ? 1 : a.modified > b.modified ? -1 : 0))

/** Whether PocketBase made it by itself, on the schedule: it names those so. */
export const automatic = (b: Backup): boolean => b.key.startsWith('@auto_pb_backup_')

/** The backup a page is about (?name=), or a 404. */
export function named(ctx: pages.Context): Backup {
  const found = list(ctx).find((b) => b.key === ctx.req.query('name'))
  if (!found) throw ctx.httpError(404)
  return found
}

/** Whether a backup or a restore is running. */
export const running = (ctx: pages.Context): boolean => !ctx.pb().health.check().data.canBackup

/** A text input as it was typed: ctx.req.body() makes numbers of digits. */
export const typed = (ctx: pages.Context, name: string): string => ctx.req.event.request.postFormValue(name).trim()
