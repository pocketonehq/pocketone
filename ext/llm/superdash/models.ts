// Every model the providers offer, one kind at a time.
import { link } from 'api'
import { find, offered } from './_private/models'
import { saved } from './_private/llm'

const perPage = 100

export const load = (ctx: pages.Context) => {
  const query = ctx.req.query()
  const { providers, kinds } = saved(ctx)
  const kind = kinds.includes(query.kind) ? query.kind : kinds[0], provider = providers.some((p) => p.name === query.provider) ? query.provider : ''
  const sort = query.sort === 'name' ? 'name' : 'price', search = (query.q ?? '').trim()
  const { models, failed } = providers.length ? offered(ctx, kind) : { models: [], failed: [] }
  const found = find(models.filter((m) => !provider || m.id.startsWith(provider + '/')), search, sort)
  const last = Math.max(1, Math.ceil(found.length / perPage))
  const page = Math.min(last, Math.max(1, Math.floor(Number(query.page)) || 1))
  return { providers, provider, kinds, kind, sort, search, clear: link(ctx, { q: '', page: '' }), failed, total: found.length, page, last, rows: found.slice((page - 1) * perPage, page * perPage) }
}
