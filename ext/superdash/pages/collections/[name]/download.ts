// The ticked records as a JSON file: one as an object, several as a list.
import { api, collection } from '../_private/records'

export const get = (ctx: pages.Context) => {
  const c = collection(ctx)
  const ids = ctx.req.query('id', { all: true })
  if (!ids.length) throw ctx.httpError(400, 'Tick the records to download first.')
  const found = api(ctx, c).getList(1, ids.length, { skipTotal: 1, filter: ids.map((id) => ctx.pb().filter('id={:id}', { id })).join('||') }).items
  const records = ids.flatMap((id) => found.find((r) => r.id === id) ?? []) // in the order of the list
  if (!records.length) throw ctx.httpError(404)
  const name = records.length === 1 ? `${c.name}_${records[0].id.replace(/[^\w.-]/g, '_')}` : `${records.length}_${c.name}_records`
  ctx.res.header('Content-Disposition', `attachment; filename="${name}.json"`)
  return ctx.res.text(JSON.stringify(records.length === 1 ? records[0] : records, null, 2))
}
