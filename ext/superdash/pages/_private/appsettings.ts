// A page for some of PocketBase's own settings, by their path in them. In a plugin:
//
//   index.ts    import settings from 'appsettings'
//               export default settings([{ key: 'meta.appName', label: 'Name', type: 'text' }], { notices: 'application' })
//   index.ets   <%- include('appsettings') %>
//
// Saved through PocketBase's API, so its checks and the app's onSettingsUpdateRequest hooks run. Only what changed is sent.
import { read, type Input } from './inputs'
import { meanwhile, print, refused } from './api'
import { notices } from './settings'

export const at = (v: any, path: string) => path.split('.').reduce((o, k) => o?.[k], v)
export function put(into: any, path: string, v: any) {
  const keys = path.split('.'), last = keys.pop()!
  keys.reduce((o, k) => (o[k] ??= {}), into)[last] = v
}

export function values(ctx: pages.Context, fields: Input[]) {
  const all = ctx.pb().settings.getAll(), out: any = {}
  for (const f of fields) {
    if (f.type === 'heading') continue
    out[f.key] = f.type === 'secret' ? '' : at(all, f.key)
    if (f.type === 'secret') out[f.key + 'Set'] = !!at(ctx.app.settings(), f.key) // the API leaves it out
  }
  return out
}

/** Saves what changed: undefined when it's saved, or what to show again. */
export function save(ctx: pages.Context, fields: Input[], was: any): any {
  const { values: now, errors } = read(ctx, fields, was)
  const again = (more: any) => {
    ctx.res.status(400)
    for (const f of fields) if (f.type === 'secret') now[f.key] = '' // never sent back to the page
    return { values: now, errors, was: print(was), ...more }
  }
  if (Object.keys(errors).length) return again({ problem: "This wasn't saved. Check the fields below." })
  if (ctx.req.event.request.postFormValue('was') !== print(was)) return again({ problem: meanwhile })
  const body: any = {}
  for (const f of fields) {
    const v = now[f.key]
    if (f.type === 'heading' || f.type === 'readonly' || (f.type === 'secret' ? v === '' : print(v) === print(was[f.key]))) continue
    put(body, f.key, v ?? '')
  }
  try {
    if (Object.keys(body).length) ctx.pb().settings.update(body)
  } catch (e) {
    const { problem, errors } = refused(e)
    const mine = Object.fromEntries(Object.entries(errors).filter(([k]) => fields.some((f) => f.key === k)))
    return again({ problem, errors: mine, more: Object.entries(errors).filter(([k]) => !(k in mine)).map(([k, m]) => `${k}: ${m}`) })
  }
}

export default (fields: Input[], options: { notices?: string } = {}): pages.Handlers => ({
  load(ctx) {
    const now = values(ctx, fields)
    return { fields, values: now, was: print(now), errors: {}, notices: options.notices ? notices(ctx, options.notices) : [] }
  },
  post(ctx) {
    return save(ctx, fields, ctx.data.values) ?? ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
  },
})
