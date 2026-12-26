// One model, with everything its provider says about it: ?kind= and ?id=.
import { kindLabel, saved } from '../_private/llm'
import { label, offered } from '../_private/models'

export const load = (ctx: pages.Context) => {
  const { kind, id } = ctx.req.query()
  if (!saved(ctx).kinds.includes(kind)) throw ctx.httpError(404)
  const model = offered(ctx, kind).models.find((m) => m.id === id)
  if (!model) throw ctx.httpError(404)
  ctx.meta('title', label(model))
  return { parents: [{ label: 'Models', href: '/_/llm/models?kind=' + kind }], model, kind: kindLabel(kind) }
}
