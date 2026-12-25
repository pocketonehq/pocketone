// Sends the browser to the API's download, which streams the file, with a file token that lasts a few minutes.
import { named } from './_private/backups'

export const get = (ctx: pages.Context) =>
  ctx.res.redirect(`/api/backups/${encodeURIComponent(named(ctx).key)}?token=${encodeURIComponent(ctx.pb().files.getToken())}`)
