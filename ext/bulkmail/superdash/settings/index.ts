// Bulk mail's settings, with what the app may send and whether bounces reach it.
import settings from 'settings'

const { load, post } = settings('bulkmail')

// Shorter help than settings/v1 has, for a page that says the rest itself.
const help: { [key: string]: string } = {
  postalAddress: 'Anti-spam laws require one. Campaigns wait for it, except notices about an account.',
  footer: 'HTML. {{unsubscribe_url}} and {{postal_address}} must be in it. {{settings_url}}, {{topic}} and {{app_name}} can be. Empty it to go back to the default.',
  unverifyOnBounce: 'Mail that only goes to verified accounts then stops until the owner confirms an address again.',
  complaintUnsubscribesAll: 'Off, a spam report stops only the topic it was about, when that is known.',
  sendWithoutReporting: "For a mail server that doesn't report bounces. Addresses that no longer work keep getting mail, which can get yours blocked.",
}

export default {
  load(ctx) {
    const page: any = load!(ctx), { values } = page.settings
    values.footer ||= values.defaultFooter // edited like any other; saving the default keeps it the default
    page.settings.info.fields = page.settings.info.fields.map((f: any) => ({ ...f, help: help[f.key] ?? f.help }))
    return { ...page, reporting: ctx.pb().send('/api/_ext/bulkmail/reporting', {}) }
  },
  post,
} satisfies pages.Handlers
