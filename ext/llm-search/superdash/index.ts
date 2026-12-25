// Every bucket, with how it's doing.
import { ask, tabs } from 'buckets'

export const load = (ctx: pages.Context) => ({ tabs: tabs('Buckets'), buckets: ask(ctx, 'buckets').buckets })
