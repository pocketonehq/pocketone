// Adds a field that starts as a copy of another.
import { load, post } from '../../../_private/savefield'

export default { load: (ctx) => load(ctx, undefined, ctx.params.id), post: (ctx) => post(ctx) } satisfies pages.Handlers
