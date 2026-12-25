import { parents } from './_private/logs'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Delete all logs')
  return { parents, total: ctx.pb().logs.getStats().reduce((n: number, s: any) => n + s.total, 0) }
}

export const post = (ctx: pages.Context) => {
  ctx.pb().logs.truncate()
  return ctx.res.redirect('/_/logs/', { status: 303, flash: 'Deleted all logs.' })
}
