// The tokens and scopes of the token API (/api/_c/api-tokens/v1), and how the pages name them.

const api = '/api/_c/api-tokens/v1'
export const superusers = '_superusers'
export const home = '/_/api-tokens/'
export const crumbs = [{ label: 'API tokens', href: home }]

export type Token = {
  id: string; name: string; prefix: string; scopes: string[]; expires: string; lastUsed: string; lastIp: string
  clientId: string; ownerCollection: string; owner: string; ownerEmail?: string
}
export type Scope = {
  name: string; title?: string; description: string; paths?: string[]; methods?: string[]; collections?: string[]
  values?: { description?: string }
}
/** Something in the app a token can reach: R only reads it, W does the rest. */
export type Row = { name: string; title: string; R?: Scope; W?: Scope }

export const tokens = (ctx: pages.Context): Token[] => ctx.pb().send(api, {}).items
export const scopes = (ctx: pages.Context): { scopes: Scope[]; collections: string[] } => ctx.pb().send(api + '/scopes', {})
export const create = (ctx: pages.Context, body: any): { token: string; record: Token } => ctx.pb().send(api, { method: 'POST', body })
export const revoke = (ctx: pages.Context, id: string) => ctx.pb().send(`${api}/${encodeURIComponent(id)}`, { method: 'DELETE' })

const reads = (s: Scope) => s.name.endsWith(':read') || (!!s.methods?.length && s.methods.every((m) => m === 'GET' || m === 'HEAD'))

// Whether full reaches every request read does. An app can register "notes" for POST only beside a "notes:read". Scopes
// matched by a function have no paths, so they never count as covered.
const covers = (full: Scope, read: Scope) => !!read.paths?.length
  && read.paths.every((p) => full.paths?.some((q) => p.startsWith(q)))
  && (!full.methods?.length || (!!read.methods?.length && read.methods.every((m) => full.methods!.includes(m))))

/** One row for each thing the scopes reach, by title. "notes" and "notes:read" share a row when the first covers the
 * second; a pair that reaches the same with the same explanation only reads. When either takes values, each has its own
 * row, so a token can hold "notes:read" beside "notes=abc". */
export function rowsOf(all: Scope[]): Row[] {
  const byName = new Map(all.map((s) => [s.name, s]))
  const paired = (full?: Scope, read?: Scope) => !!full && !!read && !full.values && !read.values && covers(full, read)
  const rows: Row[] = []
  for (const s of all) {
    if (s.name.endsWith(':read') && paired(byName.get(s.name.slice(0, -5)), s)) continue // in the other's row
    const read = byName.get(s.name + ':read')
    const row: Row = { name: s.name, title: s.title || s.name }
    if (!paired(s, read)) row[reads(s) ? 'R' : 'W'] = s
    else if (read!.description === s.description && covers(read!, s)) row.R = read
    else Object.assign(row, { R: read, W: s })
    rows.push(row)
  }
  return rows.sort((a, b) => a.title.localeCompare(b.title) || a.name.localeCompare(b.name))
}

/** A token's scope by its title: settings:read is "Extension settings (read only)". */
export function named(all: Scope[], held: string): string {
  const [name, value] = held.split(/=(.*)/)
  const s = all.find((x) => x.name === name)
  return s?.title ? s.title + (reads(s) ? ' (read only)' : '') + (value ? ': ' + value : '') : held
}
