// The app's embedding model, and how far embedding has got.
import { ask, tabs } from 'buckets'
import { models } from 'models'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Embedding model')
  const list = models(ctx, 'llm.embed/v1'), status = ask(ctx, 'status')
  return { tabs: tabs('Embedding model'), list, status, listed: list.models.some((m) => m.id === status.model), others: list.models.filter((m) => m.id !== status.model) }
}
