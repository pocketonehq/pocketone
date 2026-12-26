// Paddle's keys and webhook, as numbered steps.
import settings from 'settings'

const { load, post } = settings('paddle')

// What the webhook needs: the same as Events in webhook.go.
const events = [
  'transaction.completed',
  'transaction.payment_failed',
  'subscription.created',
  'subscription.updated',
  'subscription.activated',
  'subscription.canceled',
  'subscription.paused',
  'subscription.resumed',
  'subscription.past_due',
  'subscription.trialing',
  'adjustment.created',
  'adjustment.updated',
]

// Help shorter than the settings' own, since the steps around the inputs say the rest.
const help: { [key: string]: string } = { apiKey: "A sandbox key (pdl_sdbx_) uses Paddle's sandbox, where no money moves.", clientToken: "The checkout page loads Paddle with it. It isn't secret.", webhookSecret: '' }

export default {
  load(ctx) {
    const page: any = load!(ctx)
    const { info } = page.settings
    info.fields = info.fields.map((f: any) => ({ ...f, help: help[f.key] ?? f.help }))
    return { ...page, events, webhook: page.notices.find((n: any) => n.copy)?.copy }
  },
  post,
} satisfies pages.Handlers
