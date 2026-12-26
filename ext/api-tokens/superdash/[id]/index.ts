// One token: all it can do, and how it was used.
import { crumbs, named, scopes, token } from '../_private/tokens'

export const load = (ctx: pages.Context) => {
  const t = token(ctx), all = scopes(ctx).scopes
  ctx.meta('title', t.name || t.prefix + '…')
  return { parents: crumbs, t, can: t.scopes.map((s) => ({ title: named(all, s), scope: s, about: all.find((x) => x.name === s.split('=')[0])?.description ?? '' })) }
}
