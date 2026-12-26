// A mail template's tabs, below its status and buttons.
import { done, no, record, templateHref, templates, templatesCrumb } from './mail'

const names: [string, string][] = [['Message', ''], ['Sends', 'sends']]

export function template(ctx: pages.Context, tab: string) {
  const t = record(ctx, templates, ctx.params.id)
  ctx.meta('title', t.name)
  return { t, parents: [templatesCrumb], tabs: names.map(([label, path]) => ({ label, href: templateHref(t.id, ...(path ? [path] : [])), current: path === tab })) }
}

/** A page of its own under a mail template. */
export function step(ctx: pages.Context, title: string) {
  const t = record(ctx, templates, ctx.params.id)
  ctx.meta('title', title)
  return { t, parents: [templatesCrumb, { label: t.name, href: templateHref(t.id) }] }
}

/** Pause and Unpause, which every tab has. Undefined for another button. */
export function act(ctx: pages.Context): any {
  const paused = { pause: true, unpause: false }[ctx.req.event.request.postFormValue('action') as string]
  if (paused === undefined) return
  try {
    ctx.pb().collection(templates).update(ctx.data.t.id, { paused, paused_reason: '' })
  } catch (e) {
    return no(ctx, e)
  }
  return done(ctx, ctx.req.url.pathname, paused ? 'Paused. Sends queue and wait.' : 'Unpaused. Queued sends go out.')
}

/** Who a preview is rendered for: an address, a record of a collection by its id, or nobody in particular. */
export function about(ctx: pages.Context) {
  const sent = (name: string): string => (ctx.req.method === 'POST' ? ctx.req.event.request.postFormValue(name) : ctx.req.query(name) ?? '')
  const who = sent('who').trim(), collection = sent('collection')
  return { who, collection, about: who && !who.includes('@') ? { collection, id: who } : who }
}
