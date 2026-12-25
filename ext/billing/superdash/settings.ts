// The payment processors, and billing's settings (settings/v1).
import settings from 'settings'
import { processors } from './_private/billing'

const { load, post } = settings('billing')

export default {
  load(ctx) {
    const page = { procs: processors(ctx) }
    try {
      return { ...page, ...load!(ctx) }
    } catch (e: any) {
      if (e.status === 404) return page // the app is without ext/settings
      throw e
    }
  },
  post,
} satisfies pages.Handlers
