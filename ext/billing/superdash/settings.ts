// The payment processors, and billing's settings (settings/v1).
import settings from 'settings'
import { processors, short } from './_private/billing'

const { load, post } = settings('billing')

// What the settings are called here, where the sections around them say the rest.
const labels: { [key: string]: { label?: string; help?: string; placeholder?: string } } = {
  checkoutProcessor: { label: 'New checkouts go to', help: 'What was bought through another one keeps renewing there.' },
  payFirst: { label: 'Let visitors buy before they have an account', help: 'The purchase goes to the account with the checkout email, or to one your app makes (OnOwnerNeeded).' },
  successUrl: { label: 'After paying', placeholder: "The app's address" },
  cancelUrl: { label: 'After going back', placeholder: "The app's address" },
  proration: { label: 'When a quantity or plan changes', help: "Your code can say otherwise for each change." },
  ownerCollection: { label: 'Who buys', help: 'The auth collection whose records buy.' },
}

export default {
  load(ctx) {
    const procs = processors(ctx), all = procs.processors, page = { procs }
    let more: any
    try {
      more = load!(ctx)
    } catch (e: any) {
      if (e.status === 404) return page // the app is without ext/settings
      throw e
    }
    const { info, values } = more.settings
    const chosen = values.checkoutProcessor
    info.fields = info.fields
      // nothing to choose from
      .filter((f: any) => f.key !== 'checkoutProcessor' || all.length > 1 || (chosen && chosen !== all[0]?.name))
      .map((f: any) => ({
        ...f, ...labels[f.key],
        options: f.key !== 'checkoutProcessor' ? f.options
          : [{ value: '', label: all.length > 1 ? 'None: nobody can check out' : 'The only installed processor' }, ...all.map((p: any) => ({ value: p.name, label: short(p) + (p.configured ? '' : ' (not connected)') }))],
      }))
    return { ...page, ...more }
  },
  post,
} satisfies pages.Handlers
