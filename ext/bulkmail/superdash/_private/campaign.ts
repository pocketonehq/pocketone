// A campaign's pages. A draft is written in three steps: its message, its audience, then when to send it. Once it has been
// started, what became of it comes first.
import type { Input } from 'inputs'
import { complete } from './bits'
import { campaignHref, campaigns, campaignsCrumb, done, no, op, open, record, runs, total } from './mail'
import { save, shown } from './form'

const steps: [string, string][] = [['Message', ''], ['Audience', 'audience'], ['Send', 'schedule']]
const tabs: [string, string][] = [['Results', 'runs'], ['Message', ''], ['Audience', 'audience'], ['Schedule', 'schedule']]

export const isDraft = (c: any): boolean => !c.status || c.status === 'draft'

/** Where a campaign opens: a draft where it's written, another at what became of it. */
export const home = (c: any): string => (isDraft(c) ? campaignHref(c.id) : campaignHref(c.id, 'runs'))

type Left = { text: string; href: string; step?: string }

/** What a campaign itself still needs before it can be sent. step is the tab where that's done. */
function missing(c: any): Left[] {
  const all: Left[] = [], add = (text: string, step: string) => all.push({ text, step, href: step ? campaignHref(c.id, step) : campaignHref(c.id) })
  if (!c.subject.trim()) add('Write a subject.', '')
  if (!c.html.trim() && !c.text.trim()) add('Write the message.', '')
  if (!c.transactional && !c.topic) add('Choose a topic.', '')
  if (!c.audience?.sql && !c.audience?.collection) add('Choose who gets it.', 'audience')
  return all
}

/** Everything still to do before a campaign can be sent, the app's own setup too. r is what sending it now would do (reach). */
export function left(ctx: pages.Context, c: any, r: any): Left[] {
  const all = missing(c), settings = '/_/bulkmail/settings'
  if (!ctx.app.settings().meta.senderAddress) all.push({ text: "Set the app's sender address.", href: '/_/mail/' })
  if (!c.transactional) {
    const { postalAddress, sendWithoutReporting } = ctx.pb().send('/api/_c/settings/v1/get', { query: { extension: 'bulkmail' } }).values
    if (!postalAddress.trim()) all.push({ text: 'Add your postal address, which the footer shows.', href: settings })
    if (!sendWithoutReporting) {
      const b = ctx.pb().send('/api/_ext/bulkmail/reporting', {})
      if (!b.ok && !b.exempt) all.push({ text: 'Set up bounce reporting, so addresses that no longer work get no more mail.', href: b.setupUrl || settings })
    }
  }
  if (!all.length && r.problem) all.push({ text: r.problem[0].toUpperCase() + r.problem.slice(1), href: '' })
  if (!all.length && !r.count && !r.at && !c.repeat_days) all.push({ text: r.suppressed ? 'Everyone who matches the audience is suppressed.' : 'Nobody matches the audience now.', href: campaignHref(c.id, 'audience') })
  return all
}

/** The campaign, and what the top of each of its tabs shows. */
export function campaign(ctx: pages.Context, tab?: string) {
  const c = record(ctx, campaigns, ctx.params.id, 'topic'), draft = isDraft(c)
  const locked = c.status === 'sending' ? "It's sending. Pause it to change it." : c.status === 'canceled' ? 'It was canceled, so it stays as it is. Duplicate it to send it again.' : ''
  const waiting = c.status === 'paused' && total(ctx, runs, "campaign = {:id} && status = 'paused' && started_at = ''", { id: c.id }) > 0
  const todo = draft ? missing(c) : []
  const label = (name: string, path: string): any =>
    draft && path !== 'schedule' && !todo.some((t) => t.step === path) ? complete(name) : name
  ctx.meta('title', c.name)
  return {
    c, locked, draft,
    waiting, // paused before it started
    results: tab === 'runs',
    parents: [campaignsCrumb],
    tabs: (draft ? steps : tabs).map(([name, path]) => ({ label: label(name, path), href: campaignHref(c.id, ...(path ? [path] : [])), current: path === tab })),
  }
}

/** A page of its own under a campaign, such as the one that asks before it sends. */
export function step(ctx: pages.Context, title: string) {
  const c = record(ctx, campaigns, ctx.params.id)
  ctx.meta('title', title)
  return { c, parents: [campaignsCrumb, { label: c.name, href: home(c) }] }
}

const copied = ['subject', 'html', 'text', 'from_name', 'from_address', 'audience', 'vars', 'rate_per_sec', 'test_to', 'repeat_days', 'repeat_until', 'transactional', 'topic']

/** Pause, Resume and Duplicate, which every tab has. Undefined for another button. */
export function act(ctx: pages.Context): any {
  const { c } = ctx.data, action = ctx.req.event.request.postFormValue('action')
  try {
    switch (action) {
      case 'pause': op(ctx, 'pause', { campaign: c.id }); return done(ctx, ctx.req.url.pathname, 'Paused.')
      case 'resume': op(ctx, 'resume', { campaign: c.id }); return done(ctx, ctx.req.url.pathname, 'Resumed.')
      case 'duplicate': {
        const copy = ctx.pb().collection(campaigns).create({ ...Object.fromEntries(copied.map((k) => [k, c[k]])), name: [...`Copy of ${c.name}`].slice(0, 200).join(''), status: 'draft' })
        return done(ctx, campaignHref(copy.id), 'Duplicated. This is the copy, with no time set.')
      }
    }
  } catch (e) {
    return no(ctx, e)
  }
}

type Tab = {
  values: (c: any) => any
  fields: (ctx: pages.Context, c: any) => Input[]
  body: (ctx: pages.Context, typed: any, errors: any, c: any) => any
  load?: (ctx: pages.Context, c: any) => any
  /** The tab's buttons that don't save: undefined for another one. */
  other?: (ctx: pages.Context, action: string) => any
}

export const tab = (path: string, t: Tab): pages.Handlers => {
  const form = (c: any) => ({ collection: campaigns, record: c, values: t.values, fields: t.fields, body: t.body })
  return {
    load(ctx) {
      const page = campaign(ctx, path)
      return { ...page, ...shown(ctx, form(page.c)), ...t.load?.(ctx, page.c) }
    },
    post(ctx) {
      const { c, locked } = ctx.data, action = ctx.req.event.request.postFormValue('action')
      const other = act(ctx) ?? t.other?.(ctx, action)
      if (other) return other
      if (locked) return ctx.res.status(400), { problem: "This wasn't saved. " + locked }
      const refused = save(ctx, form(c))
      if (refused) return refused
      if (action === 'next') return done(ctx, campaignHref(c.id, path ? 'schedule' : 'audience'), 'Saved.')
      if (action.startsWith('preview')) return open(ctx, action, 'preview', campaignHref(c.id, 'preview'))
      if (action.startsWith('send')) return open(ctx, action, 'send', campaignHref(c.id, 'send'))
      return done(ctx, ctx.req.url.pathname, 'Saved.')
    },
  }
}
