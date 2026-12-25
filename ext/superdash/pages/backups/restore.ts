import { refused } from 'api'
import { named, parents, typed } from './_private/backups'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Restore backup')
  return { parents, backup: named(ctx), typed: '' }
}

export const post = (ctx: pages.Context) => {
  const { key } = ctx.data.backup, name = typed(ctx, 'confirm')
  const again = (problem: string) => (ctx.res.status(400), { problem, typed: name })
  if (name !== key) return again(`Type ${key} to restore it.`)
  try {
    ctx.pb().backups.restore(key)
  } catch (e) {
    return again(refused(e).problem)
  }
  return { started: true } // no redirect: the app is about to restart
}
