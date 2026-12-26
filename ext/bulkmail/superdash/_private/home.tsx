// The campaigns that are sending, waiting or just sent, on the home page. Nothing when there are none.
import { date, num } from 'api'
import { link } from 'ui'
import { badge } from './bits'
import { campaignHref, campaigns } from './mail'

export default (ctx: pages.Context): superdash.HomeCard | undefined => {
  const pb = ctx.pb(), week = new Date(Date.now() - 7 * 24 * 3600e3).toISOString().replace('T', ' ')
  const rows = pb.collection(campaigns).getList(1, 3, {
    skipTotal: true, sort: '-updated', fields: 'id,name,status,scheduled_at,sent,queued,skipped,failed',
    filter: pb.filter("status = 'sending' || status = 'scheduled' || status = 'paused' || (status = 'done' && finished_at >= {:week})", { week }),
  }).items
  if (!rows.length) return
  const so = (c: any) => {
    const past = c.sent + c.skipped + c.failed, all = past + c.queued
    return c.status === 'scheduled' ? date(c.scheduled_at).slice(0, 16) : c.status !== 'done' && all ? `${Math.floor((past / all) * 100)}%` : num(c.sent)
  }
  return {
    title: 'Campaigns', path: '', order: 50,
    content: <ul class="rows">{rows.map((c: any) => <li><span>{link(c.name, campaignHref(c.id))}</span><span>{so(c)} {badge(c.status)}</span></li>)}</ul>,
  }
}
