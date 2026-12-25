// Who gets no mail: from anything, or about a topic. Searching for a whole address says what it gets.
import { allTopics, causes, pageOf, suppressions, total, unsubscribes } from '../_private/mail'
import { chosenList, matching, reasons } from '../_private/lists'
import { num, refused } from 'api'

function check(ctx: pages.Context, email: string, all: any[]) {
  try {
    const s = ctx.pb().send('/api/_c/mail.suppression/v1/check', { query: { email } })
    if (s.suppressed) return `${s.email} gets no campaign mail (${reasons[s.reason]?.toLowerCase() ?? s.reason}).`
    const from = (s.topics ?? []).map((id: string) => all.find((t) => t.id === id)?.name ?? id)
    return from.length ? `${s.email} gets no mail about ${from.join(', ')}, and gets the rest.` : `${s.email} isn't suppressed, and is subscribed to every topic.`
  } catch (e) {
    return refused(e).problem
  }
}

export const load = (ctx: pages.Context) => {
  const list = chosenList(ctx), { q, pick, filter } = matching(ctx, list), page = pageOf(ctx), all = allTopics(ctx)
  const { items, totalItems, totalPages } = ctx.pb().collection(list.collection).getList(page, 50, { filter, sort: '-created', expand: list.name === 'topics' ? 'topic' : '' })
  const tab = (label: string, collection: string, href: string, name: string) => ({ label: `${label} (${num(total(ctx, collection))})`, href, current: list.name === name })
  return {
    list, q, pick, rows: items, total: totalItems, page, last: totalPages, from: causes(ctx, items),
    picks: list.name === 'topics' ? all.map((t) => [t.id, t.name]) : Object.entries(reasons),
    checked: /^\S+@\S+$/.test(q) ? check(ctx, q, all) : '',
    tabs: [tab('All mail', suppressions, '/_/bulkmail/suppressions', 'all'), tab('By topic', unsubscribes, '/_/bulkmail/suppressions?tab=topics', 'topics')],
  }
}
