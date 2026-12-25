import { refused } from 'api'
import { home, named, parents } from './_private/backups'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Delete backup')
  return { parents, backup: named(ctx) }
}

export const post = (ctx: pages.Context) => {
  const { key } = ctx.data.backup
  try {
    ctx.pb().backups.delete(key)
  } catch (e) {
    ctx.res.status(400)
    return { problem: refused(e).problem }
  }
  return ctx.res.redirect(home, { status: 303, flash: `Deleted ${key}.` })
}
