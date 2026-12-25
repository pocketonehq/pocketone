import { refused } from 'api'
import { save, saved } from '../../_private/llm'

export default {
  load(ctx) {
    const now = saved(ctx), name = ctx.params.name
    if (!now.providers.some((p) => p.name === name)) throw ctx.httpError(404)
    ctx.meta('title', `Remove ${name}`)
    return { parents: [{ label: 'Providers', href: '/_/llm/providers' }], now, name, problem: '' }
  },
  post(ctx) {
    const { now, name } = ctx.data
    try {
      save(ctx, { ...now, providers: now.providers.filter((p: any) => p.name !== name) })
    } catch (e) {
      ctx.res.status(400)
      return { problem: refused(e).problem }
    }
    return ctx.res.redirect('/_/llm/providers', { status: 303, flash: `Removed ${name}.` })
  },
} satisfies pages.Handlers
