import { locked } from 'superdash'

// Every collection by name, PocketBase's and the extensions' own (system) ones after the app's.
export const load = (ctx: pages.Context) => {
  const all = [...ctx.app.findAllCollections()].sort((a, b) => (a.name < b.name ? -1 : 1))
  const noProviders = (c: any) => c.type === 'auth' && c.oauth2.enabled && !c.oauth2.providers.length
  return { noProviders, locked: locked(ctx), groups: [{ heading: 'Pinned', rows: [], pins: true }, { rows: all.filter((c) => !c.system) }, { heading: 'System', rows: all.filter((c) => c.system) }] }
}
