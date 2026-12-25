// Bulk mail's settings, with what the app may send and whether bounces reach it.
import settings from 'settings'

const { load, post } = settings('bulkmail')

export default {
  load(ctx) {
    const page: any = load!(ctx), { values } = page.settings
    values.footer ||= values.defaultFooter // edited like any other; saving the default keeps it the default
    return { ...page, reporting: ctx.pb().send('/api/_ext/bulkmail/reporting', {}) }
  },
  post,
} satisfies pages.Handlers
