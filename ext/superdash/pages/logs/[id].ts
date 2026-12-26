import { cut } from 'api'
import { parents } from './_private/logs'

export const load = (ctx: pages.Context) => {
  try {
    const log = ctx.pb().logs.getOne(ctx.params.id)
    // a request without its query, which is in the entry below
    ctx.meta('title', cut(log.message.replace(/^([A-Z]+ \/[^?]*)\?.*$/s, '$1')) || 'Log ' + log.id)
    return { parents, log }
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}
