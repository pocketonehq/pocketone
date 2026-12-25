// Changes a field.
import { load, post } from '../../_private/savefield'

export default { load: (ctx) => load(ctx, ctx.params.id), post: (ctx) => post(ctx, ctx.params.id) } satisfies pages.Handlers
