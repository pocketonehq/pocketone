// The collections and the relations between them.
import { all, byName } from './_private/collections'
import { layout } from './_private/layout'
import { system, tabs } from './_private/tabs'

export const load = (ctx: pages.Context) => {
  const collections = byName(all(ctx))
  return { tabs: tabs(ctx, 'Fields and relations'), system: system(ctx), drawing: layout(collections.filter((c) => system(ctx) || !c.system)),
    names: Object.fromEntries(collections.map((c) => [c.id, c.name])) }
}
