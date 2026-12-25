// Adds a field of ?type=.
import { load, post } from '../_private/savefield'

export default { load: (ctx) => load(ctx), post: (ctx) => post(ctx) } satisfies pages.Handlers
