import { locked } from 'superdash'

// Every collection by name: the app's, and apart from them PocketBase's and the extensions' own (system) ones.
export const load = (ctx: pages.Context) => {
  const all = [...ctx.app.findAllCollections()].sort((a, b) => (a.name < b.name ? -1 : 1))
  const q = (ctx.req.query('q') ?? '').trim(), word = q.replace(/ /g, '').toLowerCase()
  const found = (c: core.Collection) => [c.name, c.type, c.id].join(' ').toLowerCase().includes(word) // as collections.js does
  const noProviders = (c: core.Collection) => c.type === 'auth' && c.oauth2.enabled && !c.oauth2.providers.length
  return { q, found, noProviders, any: all.some(found), locked: locked(ctx), own: all.filter((c) => !c.system), system: all.filter((c) => c.system) }
}
