// The Test button of a provider in the list: whether its saved key works.
import { saved, test } from '../../_private/llm'

export default {
  load(ctx) {
    const provider = saved(ctx).providers.find((p) => p.name === ctx.params.name)
    if (!provider) throw ctx.httpError(404)
    ctx.meta('title', `Test ${provider.name}`)
    return { parents: [{ label: 'Providers', href: '/_/llm/providers' }], provider }
  },
  post: (ctx) => ({ result: test(ctx, ctx.data.provider) }),
} satisfies pages.Handlers
