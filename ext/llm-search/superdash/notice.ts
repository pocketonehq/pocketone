// What's missing when there's no embedding model, for a page to load on its own (data-load in live.js).
import { models } from 'models'

export const load = (ctx: pages.Context) => {
  ctx.res.layout(false)
  return { list: models(ctx, 'llm.embed/v1') }
}
