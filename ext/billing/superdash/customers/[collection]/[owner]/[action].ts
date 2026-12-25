// Says what an action on an item (?item=) will do, then does it.
import { refusal } from '../../../_private/billing'
import { actions, crumbs, customer, processor } from '../../../_private/customer'

export default {
  load(ctx) {
    const name = ctx.params.action
    if (!Object.hasOwn(actions, name)) throw ctx.httpError(404)
    const action = actions[name], c = customer(ctx)
    const it = c.items.find((it) => it.id === ctx.req.query('item'))
    if (!it) throw ctx.httpError(404)
    if (!action.when(it)) throw ctx.httpError(409, `This item changed, so "${action.label}" doesn't apply to it now. Go back to the customer to see it.`)
    ctx.meta('title', action.label)
    const parents = crumbs(c)
    return { parents, back: parents[1].href, c, it, action, says: action.says({ ctx, c, it, at: processor(ctx, it) }), quantity: name === 'quantity' ? it.quantity : undefined }
  },
  post(ctx) {
    const { action, it, back } = ctx.data
    const again = (problem: string, quantity?: any) => (ctx.res.status(400), { problem, quantity })
    let quantity: any
    if (ctx.data.quantity !== undefined) {
      quantity = ctx.req.body().quantity
      if (quantity === it.quantity) return again("That's the quantity it has now.", quantity)
      if (!Number.isInteger(quantity)) return again('The quantity must be a whole number.', quantity)
    }
    let flash
    try {
      flash = action.run(ctx, it, quantity)
    } catch (e) {
      return again(refusal(e).problem, quantity)
    }
    return ctx.res.redirect(back, { status: 303, flash })
  },
} satisfies pages.Handlers
