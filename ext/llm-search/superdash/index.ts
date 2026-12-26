// Every bucket, with how it's doing.
import { ask } from 'buckets'

export const load = (ctx: pages.Context) => ({ buckets: ask(ctx, 'buckets').buckets, model: ask(ctx, 'status').model })
