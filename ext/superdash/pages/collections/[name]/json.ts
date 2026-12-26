// A collection's settings as JSON, the way PocketBase's API has them.
import { collection, crumbs, href } from '../_private/records'
import { full } from '../_private/schema'

export const load = (ctx: pages.Context) => {
  const c = collection(ctx)
  ctx.meta('title', `${c.name} as JSON`)
  return { parents: crumbs([c.name, href(c)], ['Schema', href(c, 'schema')]), coll: full(ctx, c) }
}
