// How many records each collection has, for the list of collections, which asks for it once it's there (collections.js):
// ?system=1 for the system ones. A view would have to run its query, so it isn't counted.
import { collections } from './_private/records'

export const get = (ctx: pages.Context) => {
  const system = ctx.req.query('system') !== undefined
  return ctx.res.json(Object.fromEntries(collections(ctx).filter((c) => c.system === system && !c.view).map((c) => [c.id, ctx.app.countRecords(c.name)])))
}
