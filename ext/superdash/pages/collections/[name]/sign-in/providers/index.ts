// The OAuth2 providers a collection doesn't have yet.
import { above, accounts, superusers } from '../../../_private/signin'
import { known, logo } from '../../../_private/providers'

const letters = (s: string) => s.toLowerCase().replaceAll(' ', '')

export const load = (ctx: pages.Context) => {
  const { c, coll } = accounts(ctx)
  if (c.name === superusers) throw ctx.httpError(404)
  const search = (ctx.req.query('q') ?? '').trim()
  ctx.meta('title', 'Add provider')
  const found = known(ctx).filter((k) => !coll.oauth2.providers.some((p: any) => p.name === k.name) && letters(k.name + k.displayName).includes(letters(search)))
  return { parents: above(c), c, search, providers: found.map((k) => ({ name: k.name, label: k.displayName || k.name, logo: logo(k) })) }
}
