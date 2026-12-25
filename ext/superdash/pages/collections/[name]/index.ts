// A collection's records: search, sort and pages.
import { collection, columns, crumbs, find } from '../_private/records'
import { tabs } from '../_private/schema'

const perPage = 100

export const load = (ctx: pages.Context) => {
  const c = collection(ctx)
  const query = ctx.req.query()
  const search = (query.q ?? '').trim()
  const sort = columns(c).some((f) => f.name === query.sort?.replace(/^-/, '')) ? query.sort : ''
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)

  ctx.meta('title', c.name)
  let found = { items: [] as any[], totalItems: 0, totalPages: 0 }
  let problem = ''
  try {
    found = find(ctx, c, { search, sort, page, perPage })
  } catch (e: any) {
    if (e.status !== 400 || !search) throw e
    problem = "That search isn't a filter PocketBase understands. Check the field names, and put quotes around text."
    ctx.res.status(400)
  }
  // the address of this list with something changed
  const link = (change: { [name: string]: string | number }) => {
    const all = Object.entries({ q: search, sort, page: 1, ...change }).filter(([k, v]) => v && !(k === 'page' && v === 1))
    return '?' + all.map(([k, v]) => `${k}=${encodeURIComponent(v)}`).join('&')
  }
  return { parents: crumbs(), tabs: tabs(ctx, c, 'Data'), c, columns: columns(c), search, sort, page, perPage, link, problem, rows: found.items, total: found.totalItems, last: found.totalPages }
}
