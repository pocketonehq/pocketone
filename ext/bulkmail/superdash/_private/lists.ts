// The two lists of who gets no mail: all mail (every campaign stops) and by topic (that topic's mail does).
import type { Input } from 'inputs'
import { allTopics, record, suppressions, unsubscribes } from './mail'

export type List = { name: 'all' | 'topics'; collection: string; field: 'reason' | 'topic' }
const lists: { [name: string]: List } = {
  all: { name: 'all', collection: suppressions, field: 'reason' },
  topics: { name: 'topics', collection: unsubscribes, field: 'topic' },
}
export const reasons: { [reason: string]: string } = { unsubscribed: 'Unsubscribed', bounced: 'Mail bounces', complained: 'Reported as spam', manual: 'Added by hand' }

const sources: { [source: string]: string } = {
  link: 'With the unsubscribe link', 'one-click': "With their mail app's button", manage: 'On their preferences page', js: 'By your code ($bulkmail)', ses: 'Reported by the mail provider', api: 'By the API', dashboard: 'In the dashboard',
}
export const how = (source: string): string => (source.startsWith('complaint:') ? 'Reported by the mail provider' : sources[source] ?? source)

/** The list an address names, or a 404. */
export function listOf(ctx: pages.Context): List {
  const list = lists[ctx.params.list]
  if (!list) throw ctx.httpError(404)
  return list
}
export const chosenList = (ctx: pages.Context): List => lists[ctx.req.query('tab') === 'topics' ? 'topics' : 'all']
export const listHref = (list: List) => '/_/bulkmail/suppressions' + (list.name === 'topics' ? '?tab=topics' : '')
export const crumbs = (list: List) => [{ label: 'Suppressions', href: listHref(list) }]

/** The search and the reason or topic picked, as a filter. */
export function matching(ctx: pages.Context, list: List) {
  const q = (ctx.req.query('q') ?? '').trim(), pick = ctx.req.query(list.field) ?? ''
  const filter = ctx.pb().filter([q && 'email ~ {:q}', pick && list.field + ' = {:pick}'].filter(Boolean).join(' && '), { q, pick })
  return { q, pick, filter }
}

export const inputs = (ctx: pages.Context, list: List): Input[] => [
  { key: 'email', label: 'Address', type: 'email', required: true },
  list.field === 'topic'
    ? { key: 'topic', label: 'Topic', type: 'select', required: true, options: [{ value: '', label: 'Choose a topic' }, ...allTopics(ctx).map((t) => ({ value: t.id, label: t.name }))] }
    : { key: 'reason', label: 'Reason', type: 'select', options: Object.entries(reasons).map(([value, label]) => ({ value, label })), help: 'Someone who unsubscribed still gets notices about their account. With the other reasons they get no bulk mail at all.' },
]

/** The row a page is about. */
export function row(ctx: pages.Context) {
  const list = listOf(ctx)
  return { list, r: record(ctx, list.collection, ctx.params.id, list.name === 'topics' ? 'topic' : ''), parents: crumbs(list) }
}
