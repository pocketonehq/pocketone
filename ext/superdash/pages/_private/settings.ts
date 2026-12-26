// A page for an extension's settings (settings/v1), drawn from the fields it describes. In a folder:
//
//   index.ts    import settings from 'settings'
//               export default settings('robots-txt')
//   index.ets   <%- include('settings') %>
//
// A page with more on it calls load and post itself: const { load, post } = settings('ses').
import { read } from './inputs'
import { meanwhile, print, refused } from './api'
import { href, optionsOf } from './superdash'

const api = '/api/_c/settings/v1'

/** Where an extension's settings are: its Settings tab, or its first page. Nothing for one without pages. */
function settingsPage(ctx: pages.Context, extension: string): string | undefined {
  const tabs = (optionsOf(ctx, extension).menu ?? []).flatMap((m) => m.tabs)
  return tabs.length ? href(extension, tabs.some((t) => t.path === 'settings') ? 'settings' : '') : undefined
}

/** What the extensions say on a page: 'mail' or 'application' for PocketBase's own settings, or extensions/<name>. */
export function notices(ctx: pages.Context, page: string): { title: string; text: string; copy?: string; href?: string }[] {
  let sections
  try {
    sections = ctx.pb().send(api, {}).sections
  } catch (e: any) {
    if (e.status === 404) return [] // the app is without ext/settings
    throw e
  }
  return sections.flatMap((s: any) => (s.notices ?? []).filter((n: any) => n.page === page).map((n: any) => ({ title: s.title, text: n.text, copy: n.copy, href: settingsPage(ctx, s.extension) })))
}

const page = (extension: string): pages.Handlers => {
  const get = (ctx: pages.Context) => {
    const info = ctx.pb().send(api, {}).sections.find((s: any) => s.extension === extension)
    const values = ctx.pb().send(api + '/get', { query: { extension } }).values
    return { info, values, was: print(values) }
  }
  return {
    load: (ctx) => ({ settings: get(ctx), errors: {}, notices: notices(ctx, 'extensions/' + extension) }),
    post(ctx) {
      const { info, values: saved, was } = ctx.data.settings
      const { values, errors } = read(ctx, info.fields, saved)
      const sent = ctx.req.event.request
      const testing = sent.postFormValue('action') === 'test'
      const again = (more: any) => {
        for (const f of info.fields) if (f.type === 'secret') values[f.key] = '' // never sent back to the page
        return { settings: { info, values, was }, errors, ...more }
      }
      if (!Object.keys(errors).length && (testing || sent.postFormValue('was') === was)) {
        const body: any = { ...values }
        for (const f of info.fields) {
          delete body[f.key + 'Set']
          if (f.type === 'readonly') delete body[f.key]
        }
        try {
          if (testing) {
            const { ok, message } = ctx.pb().send(api + '/test', { method: 'POST', body: { extension, values: body } })
            return again({ result: { ok, message: ok ? 'It works.' : message } })
          }
          ctx.pb().send(api + '/save', { method: 'POST', body: { extension, values: body } })
        } catch (e: any) {
          const { problem } = refused(e)
          if (testing) return again({ result: { ok: false, message: problem } })
          ctx.res.status(400)
          return again({ problem })
        }
        return ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
      }
      ctx.res.status(400)
      return again({ problem: Object.keys(errors).length ? "This wasn't saved. Check the fields below." : meanwhile })
    },
  }
}

export default page
