// Stripe's keys and webhook, as numbered steps.
import settings from 'settings'

const { load, post } = settings('stripe')

// What the webhook needs: the same as Events in webhook.go.
const events = [
  'checkout.session.completed',
  'checkout.session.async_payment_succeeded',
  'customer.subscription.created',
  'customer.subscription.updated',
  'customer.subscription.deleted',
  'customer.subscription.paused',
  'customer.subscription.resumed',
  'invoice.paid',
  'invoice.payment_failed',
  'charge.refunded',
  'charge.dispute.created',
  'charge.dispute.closed',
]

// Help shorter than the settings' own, since the steps around the inputs say the rest.
const help: { [key: string]: string } = { secretKey: "A test key (sk_test_) uses Stripe's sandbox, where no money moves." }

export default {
  load(ctx) {
    const page: any = load!(ctx)
    const { info } = page.settings
    info.fields = info.fields.map((f: any) => ({ ...f, help: help[f.key] ?? f.help }))
    return { ...page, events, webhook: page.notices.find((n: any) => n.copy)?.copy }
  },
  post,
} satisfies pages.Handlers
