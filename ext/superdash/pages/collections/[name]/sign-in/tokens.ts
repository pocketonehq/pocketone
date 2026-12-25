// How long each kind of token of a collection lasts.
import { print } from 'api'
import type { Input } from 'inputs'
import { above, accounts, save, tokens, values } from '../../_private/signin'

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const fields: Input[] = Object.entries(tokens(c)).map(([name, t]) => ({ key: name + '.duration', label: `${t.label}, in seconds`, type: 'number', min: 1, required: true }))
    const now = values(coll, fields)
    ctx.meta('title', 'Tokens')
    return { parents: above(c), c, coll, tokens: tokens(c), fields, values: now, was: print(now), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, fields, values: now } = ctx.data
    const { saved, ...again } = save(ctx, fields, { now, coll: () => coll }, (change) => Object.keys(change).length ? ctx.pb().collections.update(c.id, change) : coll)
    return saved ? ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' }) : again
  },
} satisfies pages.Handlers
