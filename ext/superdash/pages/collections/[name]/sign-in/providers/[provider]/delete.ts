// Asks before removing a provider, then removes it. Without any left, signing in with OAuth2 is turned off.
import { href } from '../../../../_private/records'
import { others as sentences } from '../../../../_private/schema'
import { above, accounts } from '../../../../_private/signin'
import { refused } from 'api'

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const p = coll.oauth2.providers.find((p: any) => p.name === ctx.params.provider)
    if (!p) throw ctx.httpError(404)
    const linked = ctx.pb().collection('_externalAuths').getList(1, 1, { filter: ctx.pb().filter('collectionRef={:c} && provider={:p}', { c: c.id, p: p.name }) }).totalItems
    ctx.meta('title', 'Remove')
    return { parents: [...above(c), { label: p.displayName || p.name, href: href(c, 'sign-in', 'providers', p.name) }], c, p, coll, linked, more: [], problem: '' }
  },
  post(ctx) {
    const { c, p, coll } = ctx.data
    const providers = coll.oauth2.providers.filter((x: any) => x.name !== p.name).map(({ name }: any) => ({ name }))
    try {
      ctx.pb().collections.update(c.id, { oauth2: { providers, ...(providers.length ? {} : { enabled: false }) } })
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { problem, more: sentences({ ...coll, oauth2: { providers } }, errors) }
    }
    return ctx.res.redirect(href(c, 'sign-in'), { status: 303, flash: `Removed ${p.name}.` })
  },
} satisfies pages.Handlers
