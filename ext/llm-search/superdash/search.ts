// What the app gets from a search, or passages drawn at random.
import { tell, tryPage, why } from 'buckets'

export const load = (ctx: pages.Context) => {
  const q = (ctx.req.query('q') ?? '').trim(), draw = !!ctx.req.query('draw')
  const page = { ...tryPage(ctx, 'search'), q, draw }, { picked } = page
  if (!draw && !q) return page
  try {
    return { ...page, found: draw ? tell(ctx, 'sample', { buckets: picked, count: 10 }) : tell(ctx, 'search', { buckets: picked, query: q, limit: 10 }) }
  } catch (e) {
    ctx.res.status(400)
    return { ...page, problem: why(e) }
  }
}
