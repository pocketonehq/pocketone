// Asks before ending every token of a kind, then does it by giving the collection a new secret for them.
import { refused } from 'api'
import { staySignedIn } from 'session'
import { href } from '../../../_private/records'
import { others } from '../../../_private/schema'
import { above, accounts, tokens } from '../../../_private/signin'

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const name = ctx.params.token, all = tokens(c)
    if (!Object.hasOwn(all, name)) throw ctx.httpError(404)
    ctx.meta('title', all[name].label)
    return { parents: [...above(c), { label: 'Tokens', href: href(c, 'sign-in', 'tokens') }], c, coll, name, token: all[name], mine: name === 'authToken' && ctx.auth!.collection().name === c.name, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, name, mine } = ctx.data
    try {
      ctx.pb().collections.update(c.id, { [name]: { secret: $security.randomString(50) } })
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { problem, more: others(coll, errors) }
    }
    if (mine) staySignedIn(ctx)
    return ctx.res.redirect(href(c, 'sign-in', 'tokens'), { status: 303, flash: 'Ended every token of that kind.' })
  },
} satisfies pages.Handlers
