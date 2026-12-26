// Creem's key and webhook, as numbered steps.
import settings from 'settings'

const { load, post } = settings('creem')

// What the webhook needs: the same as Events in webhook.go.
const events = [
  'checkout.completed',
  'subscription.active',
  'subscription.trialing',
  'subscription.paid',
  'subscription.update',
  'subscription.scheduled_cancel',
  'subscription.canceled',
  'subscription.expired',
  'subscription.past_due',
  'subscription.unpaid',
  'subscription.paused',
  'refund.created',
  'dispute.created',
]

// Help shorter than the settings' own, since the steps around the inputs say the rest.
const help: { [key: string]: string } = { apiKey: "A test key (creem_test_, shown with Test Mode on) uses Creem's test mode, where no money moves.", webhookSecret: 'Test mode has its own webhooks, each with its own secret.' }

export default {
  load(ctx) {
    const page: any = load!(ctx)
    const { info } = page.settings
    info.fields = info.fields.map((f: any) => ({ ...f, help: help[f.key] ?? f.help }))
    return { ...page, events, webhook: page.notices.find((n: any) => n.copy)?.copy }
  },
  post,
} satisfies pages.Handlers
