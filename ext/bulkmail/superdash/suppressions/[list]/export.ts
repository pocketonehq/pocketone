// The rows the list shows now, as a CSV file.
import { causes } from '../../_private/mail'
import { listOf, matching } from '../../_private/lists'

const line = (cells: string[]) => cells.map((v) => `"${v.replace(/"/g, '""')}"`).join(',') + '\n'

export default {
  get(ctx) {
    const list = listOf(ctx), byTopic = list.name === 'topics', { filter } = matching(ctx, list)
    let csv = line(['email', list.field, 'source', 'campaign', 'campaign_id', 'created'])
    for (let page = 1, last = 1; page <= last; page++) {
      const { items, totalPages } = ctx.pb().collection(list.collection).getList(page, 500, { filter, sort: '-created,id', expand: byTopic ? 'topic' : '' })
      const from = causes(ctx, items)
      for (const r of items) csv += line([r.email, byTopic ? r.expand?.topic?.name ?? r.topic : r.reason, r.source, from[r.campaign]?.name ?? '', r.campaign, r.created])
      last = totalPages
    }
    ctx.res.header('Content-Disposition', `attachment; filename="${byTopic ? 'topic-unsubscribes' : 'suppressions'}.csv"`)
    return ctx.res.text(csv)
  },
} satisfies pages.Handlers
