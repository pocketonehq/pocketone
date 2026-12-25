// Deletes every record of a collection, or the collection, once its name is typed.
import { collection, crumbs, href } from './records'
import { count, full, notView, refused, views } from './schema'

export const drop = (whole: boolean): pages.Handlers => ({
  load(ctx) {
    const c = whole ? collection(ctx) : notView(ctx, collection(ctx))
    if (whole && full(ctx, c).system) throw ctx.httpError(404)
    ctx.meta('title', whole ? 'Delete collection' : 'Delete all records')
    return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), c, whole, n: count(ctx, c), problem: '' }
  },
  post(ctx) {
    const { c } = ctx.data
    const again = (problem: string) => (ctx.res.status(400), { problem })
    if ((ctx.req.body().name ?? '').trim() !== c.name) return again(`Type ${c.name} to delete ${whole ? 'it' : 'its records'}.`)
    try {
      if (whole) ctx.pb().collections.delete(c.id)
      else ctx.pb().collections.truncate(c.id)
    } catch (e) {
      const using = views(ctx, c.name)
      return again(refused(e).problem + (whole && using.length ? ` These views may read from it: ${using.join(', ')}.` : ''))
    }
    return ctx.res.redirect(whole ? '/_/collections/' : href(c), { status: 303, flash: whole ? `Deleted ${c.name}.` : 'Deleted every record.' })
  },
})
