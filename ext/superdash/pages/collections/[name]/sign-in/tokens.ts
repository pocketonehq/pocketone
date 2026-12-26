// How long each kind of token of a collection lasts.
import { count, print } from 'api'
import type { Input } from 'inputs'
import { href } from '../../_private/records'
import { above, accounts, save, tokens, values } from '../../_private/signin'

/** Seconds in a larger unit, when they are a whole number of it. */
function long(seconds: number): string {
  const [size, unit] = [[86400, 'day'], [3600, 'hour'], [60, 'minute']].find(([size]) => seconds >= size && seconds % size === 0) ?? []
  return size ? `Now ${count(seconds / size, unit)}.` : ''
}

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const fields: Input[] = Object.entries(tokens(c)).map(([name, t]) => ({ key: name + '.duration', label: `${t.label}, in seconds`, type: 'number', min: 1, required: true, help: long(coll[name].duration) }))
    const now = values(coll, fields)
    ctx.meta('title', 'Tokens')
    return { parents: above(c), c, coll, tokens: tokens(c), fields, values: now, was: print(now), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, fields, values: now } = ctx.data
    const { saved, ...again } = save(ctx, fields, { now, coll: () => coll }, (change) => Object.keys(change).length ? ctx.pb().collections.update(c.id, change) : coll)
    return saved ? ctx.res.redirect(href(c, 'sign-in'), { status: 303, flash: 'Saved.' }) : again
  },
} satisfies pages.Handlers
