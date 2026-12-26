// Who a run of a campaign went to, and what happened to each message.
import { stateName } from './bits'
import { pageOf, sends } from './mail'

const statuses = ['queued', 'sent', 'skipped', 'failed'].map((value) => ({ value, label: stateName(value) }))

export function recipients(ctx: pages.Context, run: any) {
  const page = pageOf(ctx), q = (ctx.req.query('q') ?? '').trim(), status = statuses.find((s) => s.value === ctx.req.query('status'))?.value ?? ''
  const filter = ctx.pb().filter(['run = {:run}', status && 'status = {:status}', q && 'email ~ {:q}'].filter(Boolean).join(' && '), { run: run.id, status, q })
  const { items, totalPages } = ctx.pb().collection(sends).getList(page, 100, { filter, sort: '-updated' })
  return { run, statuses, status, q, rows: items, page, last: totalPages }
}
