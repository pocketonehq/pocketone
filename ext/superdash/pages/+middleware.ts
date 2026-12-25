// Every page of the dashboard passes here: a plugin's pages are for the accounts it allows, by default superusers. Only
// Superdash has this file; the app can't replace it.
import { pluginAt, allowed } from './_private/superdash'

export default (ctx: pages.Context, next: () => any) => {
  const file = ctx.route.file
  // the home page and "not found" are for everyone signed in
  if (!/^(index|\+404)\.\w+$/.test(file) && !allowed(pluginAt(ctx, file.split('/')[0]), ctx)) {
    throw ctx.httpError(404)
  }
  return next()
}
