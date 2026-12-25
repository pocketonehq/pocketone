// The app's pictures, for the editor of rich text (editor.js asks for them): the public ones in the records of a collection.
// A collection's name can't have a -, so this address is never one's.
import { api, collections, files, filter } from './_private/records'

const picture = /\.(png|jpe?g|gif|webp|svg|avif)$/i
const perPage = 40

export const load = (ctx: pages.Context) => {
  ctx.res.layout(false)
  const open = (c: any) => c.fields.filter((f: any) => f.type === 'file' && !f.protected)
  const all = collections(ctx).filter((c) => !c.view && open(c).length).sort((a, b) => (a.name < b.name ? -1 : 1))
  const { from, q = '', page = '1' } = ctx.req.query()
  const c = all.find((x) => x.id === from) ?? all[0]
  if (!c) return { all, pictures: [] }
  const has = open(c).map((f: any) => `${f.name}:length > 0`).join('||'), search = filter(ctx, c, q.trim())
  try {
    const found = api(ctx, c).getList(Number(page) || 1, perPage, { sort: '-@rowid', filter: search ? `(${search})&&(${has})` : has })
    const pictures = found.items.flatMap((r) => open(c).flatMap((f: any) =>
      files(ctx, c, f, r).filter((x) => picture.test(x.name)).map((x) => ({ ...x, sizes: x.thumb ? f.thumbs ?? [] : [] }))))
    return { all, c, q, pictures, page: found.page, last: found.totalPages }
  } catch (e: any) {
    if (e.status !== 400) throw e
    return { all, c, q, pictures: [], problem: true }
  }
}
