// A campaign's tabs. Each is a form that saves its own part of the campaign, below the campaign's status and buttons.
import { num } from 'api'
import type { Input } from 'inputs'
import { campaignHref, campaigns, campaignsCrumb, done, no, op, record, runs, total } from './mail'
import { save, shown } from './form'

const names: [string, string][] = [['Message', ''], ['Audience', 'audience'], ['Variables', 'variables'], ['Schedule', 'schedule'], ['Preview and test', 'preview'], ['Runs', 'runs']]

/** The campaign, and what the top of each of its pages shows. */
export function campaign(ctx: pages.Context, tab?: string) {
  const c = record(ctx, campaigns, ctx.params.id, 'topic')
  const locked = c.status === 'sending' ? "It's sending. Pause it to change it." : c.status === 'canceled' ? 'It was canceled, so it stays as it is. Duplicate it to send it again.' : ''
  const waiting = c.status === 'paused' && total(ctx, runs, "campaign = {:id} && status = 'paused' && started_at = ''", { id: c.id }) > 0
  ctx.meta('title', c.name)
  return {
    c, locked, waiting, // waiting: paused before it started
    parents: [campaignsCrumb],
    tabs: names.map(([label, path]) => ({ label: path === 'runs' ? `Runs (${num(total(ctx, runs, 'campaign = {:id}', { id: c.id }))})` : label, href: campaignHref(c.id, ...(path ? [path] : [])), current: path === tab })),
  }
}

/** A page of its own under a campaign, such as the one that asks before it sends. */
export function step(ctx: pages.Context, title: string) {
  const c = record(ctx, campaigns, ctx.params.id)
  ctx.meta('title', title)
  return { c, parents: [campaignsCrumb, { label: c.name, href: campaignHref(c.id) }] }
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
  /** The tab's buttons besides Save: undefined for another one. */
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
      return save(ctx, form(c)) ?? (action === 'preview' ? ctx.res.redirect(campaignHref(c.id, 'preview'), 303) : done(ctx, ctx.req.url.pathname, 'Saved.'))
    },
  }
}
