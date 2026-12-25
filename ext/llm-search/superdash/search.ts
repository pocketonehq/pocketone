// What the app gets from a search, or passages drawn at random.
import { ask, tabs, tell, why } from 'buckets'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Try a search')
  const buckets = ask(ctx, 'buckets').buckets
  const picked = ctx.req.query('bucket', { all: true }).filter((n) => buckets.some((b: any) => b.name === n))
  const q = (ctx.req.query('q') ?? '').trim(), draw = !!ctx.req.query('draw')
  const page = { tabs: tabs('Try a search'), buckets, picked, q, draw }
  if (!draw && !q) return page
  try {
    return { ...page, found: draw ? tell(ctx, 'sample', { buckets: picked, count: 10 }) : tell(ctx, 'search', { buckets: picked, query: q, limit: 10 }) }
  } catch (e) {
    ctx.res.status(400)
    return { ...page, problem: why(e) }
  }
}
