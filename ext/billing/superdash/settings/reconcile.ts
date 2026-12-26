// Re-reads every item from its processor: a dry run that says what would change, or for real.
import { call, refusal } from '../_private/billing'

export default {
  load(ctx) {
    ctx.meta('title', 'Compare with the processors')
    return { parents: [{ label: 'Checkout', href: '/_/billing/settings' }] }
  },
  post(ctx) {
    const dryRun = ctx.req.body().action !== 'reconcile'
    try {
      return { dryRun, found: call(ctx, 'reconcile', { dryRun }) }
    } catch (e) {
      ctx.res.status(400)
      return { problem: refusal(e).problem }
    }
  },
} satisfies pages.Handlers
