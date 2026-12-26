// The databases' sizes, compacting them now, and the schedule (its settings/v1 section). On a host that compacts its
// apps' databases itself, only the host's schedule and last run.
import settings from 'settings'
import { date, refused } from 'api'

const { load, post } = settings('vacuum')
const api = '/api/_ext/vacuum'
const when = (t?: string) => t && date(new Date(t).toISOString()) + ' UTC'

function status(ctx: pages.Context) {
  try {
    const { enabled, next, last } = ctx.pb().send('/api/_c/vacuum/v1', {})
    return { next: enabled && when(next), last: last && { ...last, at: when(last.at) } }
  } catch (e: any) {
    if (e.status === 404) return {} // the host has it turned off
    throw e
  }
}

export default {
  load(ctx) {
    const page: any = load!(ctx)
    const own = page.settings.info.readOnly ? undefined : ctx.pb().send(api, {})
    if (own) page.settings.info.description = '' // the page says it above the sizes
    return { ...page, status: status(ctx), own }
  },
  post(ctx) {
    if (ctx.req.event.request.postFormValue('action') !== 'compact') return post!(ctx)
    try {
      const { running } = ctx.pb().send(api + '/run', { method: 'POST' })
      const flash = running ? 'Compacting takes a while. Reload this page to see how it went.' : 'Finished. See the last run below.'
      return ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash })
    } catch (e) {
      ctx.res.status(400)
      return refused(e)
    }
  },
} satisfies pages.Handlers
