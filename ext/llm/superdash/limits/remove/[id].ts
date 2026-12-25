import { refused } from 'api'
import { limitId, save, saved, type Limit } from '../../_private/llm'
import { words } from '../../_private/limits'

export default {
  load(ctx) {
    const now = saved(ctx)
    const old = now.limits.find((l) => limitId(l) === ctx.params.id)
    if (!old) throw ctx.httpError(404)
    ctx.meta('title', 'Remove limit')
    return { parents: [{ label: 'Limits', href: '/_/llm/limits' }], now, old, words: words(old), problem: '' }
  },
  post(ctx) {
    const { now, old } = ctx.data
    try {
      save(ctx, { ...now, limits: now.limits.filter((l: Limit) => l !== old) })
    } catch (e) {
      ctx.res.status(400)
      return { problem: refused(e).problem }
    }
    return ctx.res.redirect('/_/llm/limits', { status: 303, flash: 'Removed the limit.' })
  },
} satisfies pages.Handlers
