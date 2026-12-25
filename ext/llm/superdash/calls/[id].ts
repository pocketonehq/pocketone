// One call in the ledger, with everything it recorded.
import { people } from '../_private/usage'

export const load = (ctx: pages.Context) => {
  let call
  try {
    call = ctx.pb().collection('_llm_calls').getOne(ctx.params.id)
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
  ctx.meta('title', 'Call')
  return { parents: [{ label: 'Usage', href: '/_/llm/' }], call, names: people(ctx, [call.subject]) }
}
