// One API rule of every collection that has it, side by side.
import { all, byName } from '../_private/collections'
import { kinds, system, views } from '../_private/tabs'

export const load = (ctx: pages.Context) => {
  const kind = kinds.find((k) => k.name === ctx.req.query('rule')) ?? kinds[0]
  ctx.meta('title', kind.label + ' rule')
  return { tabs: views(ctx, kind), system: system(ctx), kind,
    rows: byName(all(ctx)).filter((c) => (system(ctx) || !c.system) && kind.has(c)).map((c) => ({ c, rule: kind.of(c) })) }
}
