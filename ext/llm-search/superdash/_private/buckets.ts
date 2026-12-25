// What Search's pages share: calls to llm.search/v1, addresses, and buckets and sources in words.
import { count, date } from 'api'

const contract = '/api/_c/llm.search/v1/'
export const own = '/api/_ext/llm-search/' // this extension's routes for these pages (screens.go)

export const ask = (ctx: pages.Context, op: string, query: any = {}) => ctx.pb().send(contract + op, { query })
export const tell = (ctx: pages.Context, op: string, body: any) => ctx.pb().send(contract + op, { method: 'POST', body })

/** Why a call was refused, a provider's failure (a 5xx) included. Anything but a contract's own answer is thrown on. */
export function why(e: any): string {
  if (!e.response?.code || !e.response.message) throw e
  return e.response.message
}

export const root = '/_/llm-search'
const query = (q: any) => {
  const all = Object.entries(q).filter(([, v]) => v !== undefined && v !== '')
  return all.length ? '?' + all.map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`).join('&') : ''
}
/** The address of a bucket, or of one of its pages. */
export const href = (bucket: string, page = '', q: any = {}) => `${root}/buckets/${encodeURIComponent(bucket)}${page && '/' + page}${query(q)}`
export const documentHref = (d: { bucket: string; source: string; name: string }) => href(d.bucket, 'document', { source: d.source, name: d.name })
export const recordHref = (r: { collection: string; id: string }) => `/_/collections/${encodeURIComponent(r.collection)}/records/${encodeURIComponent(r.id)}`

/** The tabs of Search itself. */
export const tabs = (current: string) =>
  [['Buckets', ''], ['Try a search', 'search'], ['Try a chat', 'chat'], ['Embedding model', 'model']].map(([label, page]) => ({ label, href: `${root}/${page}`, current: label === current }))
export const crumbs = (...more: { label: string; href: string }[]) => [{ label: 'Search', href: root + '/' }, ...more]

/** The bucket in the address, or a 404. */
export function bucket(ctx: pages.Context) {
  try {
    return ask(ctx, 'bucket', { name: ctx.params.bucket })
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}
export const sources = (ctx: pages.Context): any[] => ask(ctx, 'sources', { bucket: ctx.params.bucket }).sources
/** The source in ?source=, or a 404. */
export function source(ctx: pages.Context) {
  const src = sources(ctx).find((s) => s.name === ctx.req.query('source'))
  if (!src) throw ctx.httpError(404)
  return src
}

export const titleOf = (b: any): string => b.title || b.name
/** One of a bucket's tabs. */
export function bucketTab(ctx: pages.Context, b: any, current: string) {
  ctx.meta('title', titleOf(b))
  return { b, parents: crumbs(), tabs: [['Sources', ''], ['Documents', 'documents'], ['Add', 'add'], ['Settings', 'settings']].map(([label, page]) => ({ label, href: href(b.name, page), current: label === current })) }
}
/** A page below one of a bucket's tabs. */
export function below(ctx: pages.Context, b: any, title: string, ...more: { label: string; href: string }[]) {
  ctx.meta('title', title)
  return { b, parents: crumbs({ label: titleOf(b), href: href(b.name) }, ...more) }
}

/** What's asked before a source takes the place of one with the same name: '' when there is none. */
export function replaces(list: any[], name: string): string {
  const same = list.find((s) => s.name === name)
  return same ? `Replace ${name} (${count(same.documents, 'document')})? Unchanged files cost nothing; files it no longer has are removed.` : ''
}

export const cost = (micro: number): string => (micro ? '$' + (micro / 1e6).toFixed(micro < 10000 ? 4 : 2) : '')

function span(ms: number): string {
  const m = Math.round(Math.abs(ms) / 60000)
  if (m < 1) return ''
  if (m < 60) return `${m} min`
  const h = Math.round(m / 60)
  return h < 24 ? `${h} h` : count(Math.round(h / 24), 'day')
}
const ago = (at: string) => { const s = span(Date.now() - Date.parse(at)); return s ? s + ' ago' : 'just now' }
const until = (at: string) => { const s = span(Date.parse(at) - Date.now()); return s ? 'in ' + s : 'any moment' }

const kinds: any = { file: 'File', text: 'Pasted text', folder: 'Dropped folder', dir: 'Folder on the server', zip: 'Zip', page: 'Web page', git: 'Git repository', collection: 'Collection' }
const every: any = { hour: 'every hour', day: 'every day', week: 'every week' }

/** What a source is and where it comes from, in one line. */
export function about(s: any): string {
  const bits = [kinds[s.kind] ?? s.kind]
  if (s.kind === 'page' || s.kind === 'git') bits.push(s.every ? 'read ' + every[s.every] : 'read when you refresh it')
  if (s.kind === 'collection') bits.push(s.fields.join(', ') + (s.filter ? ' where ' + s.filter : ''), 'kept in sync')
  if (s.kind === 'dir') {
    if (s.include?.length) bits.push(s.include.join(', '))
    bits.push('checked every 5 minutes')
    if (s.pageURL) bits.push('links to ' + s.pageURL)
  }
  if (s.costMicroUSD) bits.push(cost(s.costMicroUSD) + ' to embed')
  return bits.join(' · ')
}
/** When a source was read and when it's read next, with the exact times. */
export const reads = (s: any): { text: string; at: string }[] => [
  ...(s.refreshed ? [{ text: 'read ' + ago(s.refreshed), at: date(s.refreshed) + ' UTC' }] : []),
  ...(s.next ? [{ text: 'next check ' + until(s.next), at: date(s.next) + ' UTC' }] : []),
]

/** What Refresh does for each kind of source that has it. */
export const refreshes: any = {
  page: 'Fetch the page again now', git: 'Read the repository again now', collection: 'Read every record again now',
  zip: 'Split the zip again now', dir: 'Read the folder again now: changed files are embedded again, removed ones leave',
}
export const replaceable = (s: any): boolean => s.kind === 'file' || s.kind === 'zip'

/** tone is the color of its badge; without one, something bad is red and something busy blue. */
export type State = { text: string; error?: string; bad?: boolean; busy?: boolean; tone?: 'ok' | 'warn' | 'info' }
/** How a source is doing. model is the app's embedding model, '' for none. */
export function sourceState(s: any, model: string): State {
  if (s.status === 'error') return { text: "Couldn't read it", error: s.error, bad: true }
  if (s.status === 'reading') return { text: 'Reading…', busy: true }
  if (s.pending && !model) return { text: 'Waiting for an embedding model', error: s.error, tone: 'warn' }
  if (s.pending) return { text: `Embedding: ${s.embedded} of ${count(s.chunks, 'chunk')}`, busy: true, error: s.error }
  return { text: 'Ready to search', error: s.error, tone: 'ok' }
}
/** How a document is doing. */
export function documentState(d: any, model: string): State {
  if (d.status === 'ready') return { text: 'Ready', tone: 'ok' }
  if (d.status === 'error') return { text: 'Failed', error: d.error, bad: true }
  if (!model) return { text: 'Waiting for an embedding model', tone: 'warn' }
  if (d.status === 'embedding' || d.embedded > 0) return { text: `Embedding: ${d.embedded} of ${count(d.chunks, 'chunk')}`, busy: true }
  return { text: 'In line', busy: true }
}
export function bucketState(b: any): State {
  if (b.errors) return { text: `${b.errors} failed`, bad: true }
  if (!b.documents) return { text: 'Empty' }
  return b.pending ? { text: `${count(b.pending, 'document')} waiting to be embedded`, tone: 'info' } : { text: 'Ready to search', tone: 'ok' }
}
