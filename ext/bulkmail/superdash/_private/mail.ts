// What the Mail pages share: the collections, bulk mail's operations, topics, and who caused what.
import { refused } from 'api'

export const campaigns = '_bulkmail_campaigns'
export const runs = '_bulkmail_runs'
export const sends = '_bulkmail_sends'
export const topics = '_bulkmail_topics'
export const templates = '_bulkmail_templates'
export const templateSends = '_bulkmail_template_sends'
export const suppressions = '_bulkmail_suppressions'
export const unsubscribes = '_bulkmail_unsubscribes'

/** An operation of bulkmail/v1. */
export const op = (ctx: pages.Context, name: string, body: any) => ctx.pb().send('/api/_c/bulkmail/v1/' + name, { method: 'POST', body })
/** One of bulk mail's own routes for these pages (screens.go). */
export const ext = (ctx: pages.Context, path: string, body: any) => ctx.pb().send('/api/_ext/bulkmail/' + path, { method: 'POST', body })
export const reach = (ctx: pages.Context, campaign: string) => ctx.pb().send('/api/_ext/bulkmail/reach', { query: { campaign } })

/** A record, or a 404. */
export function record(ctx: pages.Context, collection: string, id: string, expand = '') {
  try {
    return ctx.pb().collection(collection).getOne(id, { expand })
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}

/** How many records a filter matches. */
export const total = (ctx: pages.Context, collection: string, filter = '', params = {}): number =>
  ctx.pb().collection(collection).getList(1, 1, { fields: 'id', filter: ctx.pb().filter(filter, params) }).totalItems

/** The ?page= of a list. */
export const pageOf = (ctx: pages.Context): number => Math.max(1, Math.floor(Number(ctx.req.query('page'))) || 1)

export const allTopics = (ctx: pages.Context): any[] => ctx.pb().collection(topics).getFullList({ sort: 'sort,created' })

// The Topic select's choices that aren't topics.
const transactional = '-transactional', another = '-new'

/** The inputs that choose what mail is about, for a campaign and a mail template (topic.ets). */
export const topicFields = (ctx: pages.Context) => [
  {
    key: 'topic', label: 'Topic', type: 'select' as const,
    options: [{ value: '', label: 'Choose a topic' }, ...allTopics(ctx).map((t) => ({ value: t.id, label: t.name })), { value: another, label: 'A new topic…' }, { value: transactional, label: 'None: a notice about their account' }],
  },
  { key: 'new_topic', label: 'Name of the new topic', type: 'text' as const, placeholder: 'New sponsors' },
]
export const topicValues = (c: any) => ({ topic: c.transactional ? transactional : c.topic, new_topic: '' })

/** The record's topic as it was chosen, once its new topic is made. */
export function pickTopic(ctx: pages.Context, typed: any, errors: any) {
  if (typed.topic === another && !typed.new_topic) errors.new_topic = 'Name the new topic.'
  else if (typed.new_topic && ['', another].includes(typed.topic)) {
    if (!Object.keys(errors).length) {
      try {
        typed.topic = ctx.pb().collection(topics).create({ name: typed.new_topic }).id
        typed.new_topic = ''
      } catch (e) {
        const { problem, errors: why } = refused(e)
        errors.new_topic = why.name ?? problem
      }
    }
  } else if (!typed.topic) errors.topic = "Choose a topic, or that it's a notice about their account."
  return { transactional: typed.topic === transactional, topic: typed.topic === transactional ? '' : typed.topic }
}

export type Cause = { name: string; href: string; template?: boolean }

/** Names and links for what a list says mail came from: a campaign, one of its runs (in older mail) or a mail template. */
export function causes(ctx: pages.Context, rows: any[]): { [id: string]: Cause } {
  const ids = [...new Set<string>(rows.map((r) => r.campaign).filter(Boolean))], found: { [id: string]: Cause } = {}
  for (let i = 0; i < ids.length; i += 40) { // so an export doesn't make one huge filter
    const some = ids.slice(i, i + 40)
    const filter = ctx.pb().filter(some.map((_, i) => `id = {:i${i}}`).join(' || '), Object.fromEntries(some.map((id, i) => ['i' + i, id])))
    const get = (collection: string, options = {}) => ctx.pb().collection(collection).getFullList({ filter, ...options })
    for (const c of get(campaigns, { fields: 'id,name' })) found[c.id] = { name: c.name, href: campaignHref(c.id) }
    for (const r of get(runs, { expand: 'campaign' })) found[r.id] = { name: `${r.expand.campaign.name}, run ${r.n}`, href: campaignHref(r.campaign, 'runs', r.id) }
    for (const t of get(templates, { fields: 'id,name' })) found[t.id] = { name: t.name, href: templateHref(t.id), template: true }
  }
  return found
}

const under = (folder: string) => (id: string, ...path: string[]) => ['/_/bulkmail', folder, id, ...path].join('/')
export const campaignHref = under('campaigns')
export const templateHref = under('templates')
export const campaignsCrumb = { label: 'Campaigns', href: '/_/bulkmail/' }
export const templatesCrumb = { label: 'Templates', href: '/_/bulkmail/templates' }
export const topicsCrumb = { label: 'Topics', href: '/_/bulkmail/topics' }

/** Sends a list back to its form's page with a message. */
export const done = (ctx: pages.Context, to: string, flash: string) => ctx.res.redirect(to, { status: 303, flash })

/** A page to go to after a save: over this one in a panel, when bulkmail.js asked for that, or as a page of its own. */
export const open = (ctx: pages.Context, action: string, name: string, href: string) =>
  ctx.res.redirect(action.endsWith('-panel') ? `${ctx.req.url.pathname}?open=${name}` : href, 303)

/** What an operation refused, shown on the page. */
export function no(ctx: pages.Context, e: any) {
  const { problem } = refused(e)
  ctx.res.status(400)
  return { problem }
}
