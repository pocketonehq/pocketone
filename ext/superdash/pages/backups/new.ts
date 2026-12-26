import { home, list, parents, running, typed } from './_private/backups'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'New backup')
  return { parents, name: '', error: '', filesElsewhere: ctx.app.settings().s3.enabled }
}

// The API answers once the backup is made, which can take longer than a browser, a proxy or the app's JS limits wait. So
// this starts it as the API does, with the API's checks, and waits only for a quick one.
export const post = async (ctx: pages.Context) => {
  const name = typed(ctx, 'name')
  const again = (more: { problem?: string; error?: string }) => (ctx.res.status(400), { name, problem: "The backup wasn't started. Check the name.", ...more })
  if (name && (!/^[a-z0-9_-]+\.zip$/.test(name) || name.length > 150)) return again({ error: 'Use a-z, 0-9, _ and -, and end it with .zip.' })
  if (name && list(ctx).some((b) => b.key === name)) return again({ error: 'There is a backup with this name.' })
  if (running(ctx)) return again({ problem: "Another backup or restore is running. Try again when it's done." })

  let slow = false
  const making = ctx.app.createBackup.async(name).then(() => '', (e: any) => {
    if (slow) ctx.log.error(`The backup ${name} failed:`, String(e))
    return `The backup failed: ${e.message}`
  })
  const failed = await Promise.race([making, new Promise<undefined>((resolve) => setTimeout(resolve, 1500))])
  if (failed) return again({ problem: failed })
  slow = failed === undefined
  return ctx.res.redirect(home, { status: 303, flash: slow ? 'The backup has started. It can take a while, and you can leave this page.' : 'Made the backup.' })
}
