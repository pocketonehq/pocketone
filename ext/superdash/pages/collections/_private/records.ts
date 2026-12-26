// What the record pages share: a collection's fields, values as text, and searching. Records are read and saved through
// PocketBase's API as the signed-in superuser, so its checks and the app's request hooks run.

import { cut } from 'api'

export { cut }
export type Field = { id: string; name: string; type: string; hidden: boolean; help: string; required: boolean; presentable: boolean; [option: string]: any }
export type Collection = { id: string; name: string; type: string; system: boolean; view: boolean; auth: boolean; fields: Field[] }

export const plain = (v: any) => JSON.parse(JSON.stringify(v))

/** Every collection, read once for each request. */
export function collections(ctx: pages.Context): Collection[] {
  return (ctx.data.collections ??= plain([...ctx.app.findAllCollections()]).map((c: any): Collection => ({
    id: c.id, name: c.name, type: c.type, system: c.system, view: c.type === 'view', auth: c.type === 'auth',
    fields: c.fields.filter((f: Field) => f.name !== 'tokenKey'), // PocketBase's API never shows it either
  })))
}

/** A collection by name, or by id for links from a relation: a 404 when it isn't there. */
export function collection(ctx: pages.Context, name = ctx.params.name): Collection {
  const c = collections(ctx).find((c) => c.name === name || c.id === name)
  if (!c) throw ctx.httpError(404)
  return c
}

export const api = (ctx: pages.Context, c: Collection) => ctx.pb().collection(c.name)

/** One record, or a 404. */
export function record(ctx: pages.Context, c: Collection, id = ctx.params.id) {
  try {
    return api(ctx, c).getOne(id, { expand: expands(c.fields) })
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}

export const href = (c: { name: string }, ...path: string[]) => ['/_/collections', c.name, ...path].map((p, i) => (i ? encodeURIComponent(p) : p)).join('/')
export const recordHref = (c: { name: string }, id: string) => href(c, 'records', id)

/** The list someone came from, with its search and page: ?back= has it, or the address of the page the link was on. It's
 * another collection's when the record was opened from a relation there. Without either it's c's own. */
export function cameFrom(ctx: pages.Context, c: { name: string }): string {
  const at = ctx.req.query('back') || ctx.req.header('referer').replace(/^https?:\/\/[^/]*/, '')
  return at[0] === '?' ? href(c) + at : /^\/_\/collections\/\w+\/?(\?|$)/.test(at) ? at : href(c)
}
/** An address of c's that knows the list to go back to. */
export function withBack(to: string, c: { name: string }, back: string, query: { [name: string]: string } = {}): string {
  const own = href(c)
  const all = { ...query, ...(back === own ? {} : { back: back.startsWith(own + '?') ? back.slice(own.length) : back }) }
  return [to, Object.entries(all).map(([k, v]) => `${k}=${encodeURIComponent(v)}`).join('&')].filter(Boolean).join('?')
}

export const crumbs = (...parts: [string, string][]) => [{ label: 'Collections', href: '/_/collections/' }, ...parts.map(([label, href]) => ({ label, href }))]

/** The columns of a collection's table. */
export const columns = (c: Collection) => c.fields.filter((f) => f.type !== 'password')
export const expands = (fields: Field[]) => fields.filter((f) => f.type === 'relation').map((f) => f.name).join(',')

/** The first column of a collection's table, which opens the record: what it goes by when that's text, or the id. */
export const lead = (c: Collection): Field =>
  c.fields.find((f) => f.name === labelFields(c)[0] && ['text', 'email', 'url', 'number', 'select', 'date'].includes(f.type)) ?? c.fields.find((f) => f.name === 'id')!
/** The columns of a collection's table, in order: what opens the record, the id, and the rest. */
export function tableColumns(c: Collection): Field[] {
  const first = [lead(c), c.fields.find((f) => f.name === 'id')!]
  return [...new Set([...first, ...columns(c)])]
}

// The columns someone hid, by the fields' ids, in a cookie for the collection's own pages. The first is always shown.
const cookie = 'superdash_columns'
export function shownColumns(ctx: pages.Context, c: Collection): Field[] {
  const off = ctx.req.cookie(cookie)?.split(',') ?? []
  return tableColumns(c).filter((f, i) => !i || !off.includes(f.id))
}
export function hideColumns(ctx: pages.Context, c: Collection, off: Field[]) {
  if (off.length) ctx.res.cookie(cookie, off.map((f) => f.id).join(','), { path: href(c), maxAge: 400 * 24 * 60 * 60 })
  else ctx.res.clearCookie(cookie, { path: href(c) })
}

// When a collection marks no field presentable, the first of these names it has. An account always has an email field.
const usual = ['title', 'name', 'slug', 'email', 'username', 'nickname', 'displayName', 'label', 'subject', 'topic', 'message', 'heading', 'headline', 'header', 'caption', 'key', 'identifier']

const marked = (c: Collection) => c.fields.filter((f) => f.presentable && f.type !== 'password').map((f) => f.name)
const unmarked = (c: Collection) => [...(c.auth ? ['email'] : []), ...usual].filter((n) => c.fields.some((f) => f.name === n))

/** The fields a record goes by. */
export function labelFields(c: Collection): string[] {
  const names = marked(c)
  return names.length ? names : unmarked(c).slice(0, 1)
}

/** What a record goes by, such as its title: its id when it has nothing better. */
export function label(c: Collection, rec: any): string {
  const names = marked(c), said = (n: string) => text(rec[n])
  return cut(names.length ? names.map(said).filter(Boolean).join(', ') : unmarked(c).map(said).find(Boolean) ?? '', 60) || rec.id
}

/** A value as text. */
export function text(v: any): string {
  if (v === null || v === undefined) return ''
  if (Array.isArray(v) && v.every((x) => typeof x === 'string')) return v.join(', ')
  return typeof v === 'object' ? JSON.stringify(v) : String(v)
}

export const many = (f: Field) => f.maxSelect > 1
export const mapHref = ({ lon, lat }: { lon: string | number; lat: string | number }) => `https://www.openstreetmap.org/?mlat=${Number(lat)}&mlon=${Number(lon)}#map=14/${Number(lat)}/${Number(lon)}`
export const list = (v: any): any[] => (Array.isArray(v) ? v : v === '' || v === null || v === undefined ? [] : [v])

/** Links to a record's files, with a small picture for the images. */
export function files(ctx: pages.Context, c: Collection, f: Field, rec: any) {
  const names: string[] = list(rec[f.name])
  if (!names.length) return []
  // a protected file needs a short-lived token
  const token = f.protected ? (ctx.data.fileToken ??= ctx.pb().files.getToken()) : ''
  return names.map((name) => {
    const url = `/api/files/${c.id}/${encodeURIComponent(rec.id)}/${encodeURIComponent(name)}`
    return { name, url: url + (token && '?token=' + token),
      thumb: /\.(png|jpe?g|gif|webp)$/i.test(name) ? url + '?thumb=100x100' + (token && '&token=' + token) : '' }
  })
}

/** A search as PocketBase's filter: a filter as it is, and plain words as text to find in any field. */
export function filter(ctx: pages.Context, c: Collection, search: string): string {
  if (!search || /[=~<>]/.test(search)) return search
  const q = search.replace(/^["'`]|["'`]$/g, '')
  return c.fields.filter((f) => !f.hidden && f.type !== 'password').map((f) => ctx.pb().filter(`${f.name}?~{:q}`, { q })).join('||')
}

/** A page of records. Newest first unless sort is one of the columns, with a - for descending. */
export function find(ctx: pages.Context, c: Collection, { search = '', sort = '', page = 1, perPage = 100, shown = c.fields }) {
  const f = c.fields.find((f) => f.name === sort.replace(/^-/, ''))
  let by = c.view ? '' : '-@rowid' // a view has no rowid, and its query sets the order
  if (f) {
    const to = f.type === 'relation' ? collections(ctx).find((x) => x.id === f.collectionId) : undefined
    const names = to ? labelFields(to).map((n) => `${f.name}.${n}`) : []
    by = (names.length ? names : [f.name]).map((n) => (sort.startsWith('-') ? '-' : '') + n).join(',')
  }
  return api(ctx, c).getList(page, perPage, { filter: filter(ctx, c, search), sort: by, expand: expands(shown) })
}

/** What PocketBase said when it refused something. */
export const refusal = (e: any): { message: string; fields: { [name: string]: string } } => {
  if (!(e.status >= 400 && e.status < 500)) throw e
  const fields: { [name: string]: string } = {}
  for (const [name, v] of Object.entries<any>(e.response?.data ?? {})) if (v?.message) fields[name] = v.message
  return { message: e.response?.message || 'PocketBase refused this.', fields }
}
