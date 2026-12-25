// The address other pages link to for a collection's API: its first call.
import { at, collection } from '../_private/calls'

export const get = (ctx: pages.Context) => ctx.res.redirect(at(collection(ctx).name, 'list', ctx.req.query('code')))
