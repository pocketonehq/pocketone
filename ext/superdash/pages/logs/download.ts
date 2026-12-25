// The ticked entries as a JSON file: one as an object, several as a list, the newest first.
import type { Log } from './_private/logs'

const stamp = (log: Log) => log.created.replace(' ', 'T').replace(/[-:.]/g, '')

export const get = (ctx: pages.Context) => {
  const ids = ctx.req.query('id', { all: true })
  if (!ids.length) throw ctx.httpError(400, 'Tick the entries to download first.')
  const filter = ids.map((id) => ctx.pb().filter('id={:id}', { id })).join('||')
  const logs: Log[] = ctx.pb().logs.getList(1, ids.length, { skipTotal: 1, sort: '-created', filter }).items
  if (!logs.length) throw ctx.httpError(404)
  const name = logs.length === 1 ? `log_${stamp(logs[0])}` : `${logs.length}_logs_${stamp(logs.at(-1)!)}_to_${stamp(logs[0])}`
  ctx.res.header('Content-Disposition', `attachment; filename="${name}.json"`)
  return ctx.res.text(JSON.stringify(logs.length === 1 ? logs[0] : logs, null, 2))
}
