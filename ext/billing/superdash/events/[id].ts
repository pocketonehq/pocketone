// One webhook event in full.
import { EVENTS, find, title } from '../_private/billing'

export const load = (ctx: pages.Context) => {
  const event = find(ctx, EVENTS, ctx.params.id)
  ctx.meta('title', event.type || event.kind)
  return { parents: [{ label: 'Events', href: '/_/billing/events' }], event, at: title(ctx, event.processor) }
}
