import { parents } from './_private/logs'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Log ' + ctx.params.id)
  try {
    return { parents, log: ctx.pb().logs.getOne(ctx.params.id) }
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}
