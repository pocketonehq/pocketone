// A collection's records: search, sort and pages, and which columns to show.
import { collection, columns, crumbs, find, hideColumns, shownColumns, tableColumns } from '../_private/records'
import { tabs } from '../_private/schema'

const perPage = 100

export const load = (ctx: pages.Context) => {
  const c = collection(ctx), shown = shownColumns(ctx, c)
  const query = ctx.req.query()
  const search = (query.q ?? '').trim()
  const sort = columns(c).some((f) => f.name === query.sort?.replace(/^-/, '')) ? query.sort : ''
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)

  ctx.meta('title', c.name)
  let found = { items: [] as any[], totalItems: 0, totalPages: 0 }
  let problem = ''
  try {
    found = find(ctx, c, { search, sort, page, perPage, shown })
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
  return { parents: crumbs(), tabs: tabs(ctx, c, 'Data'), c, columns: shown, all: tableColumns(c), search, sort, page, perPage, link, problem, rows: found.items, total: found.totalItems, last: found.totalPages }
}

export const post = (ctx: pages.Context) => {
  const { c } = ctx.data
  ctx.req.body() // reads the form
  const picked = [...(ctx.req.event.request.postForm?.column ?? [])]
  hideColumns(ctx, c, tableColumns(c).filter((f, i) => i && !picked.includes(f.name)))
  return ctx.res.redirect(ctx.req.url.pathname + ctx.req.url.search, { status: 303 })
}
