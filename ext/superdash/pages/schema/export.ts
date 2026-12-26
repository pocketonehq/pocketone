// The collections as JSON, all of them until some are chosen.
import { all, byType } from './_private/collections'
import { transfer } from './_private/tabs'

export default {
  load(ctx) {
    ctx.meta('title', 'Export')
    const collections = byType(all(ctx))
    const picked = ctx.req.query('pick') ? ctx.req.query('id', { all: true }) : collections.map((c) => c.id)
    return { tabs: transfer('export'), collections, picked, chosen: !!ctx.req.query('pick'), json: JSON.stringify(collections.filter((c) => picked.includes(c.id)), null, 2) }
  },
  get(ctx) {
    if (ctx.req.query('download')) return ctx.res.header('Content-Disposition', 'attachment; filename="pb_schema.json"').text(ctx.data.json)
  },
} satisfies pages.Handlers
