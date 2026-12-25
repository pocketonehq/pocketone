// Every collection by name, PocketBase's and the extensions' own (system) ones after the app's.
export const load = (ctx: pages.Context) => {
  const all = [...ctx.app.findAllCollections()].sort((a, b) => (a.name < b.name ? -1 : 1))
  return { groups: [{ rows: all.filter((c) => !c.system) }, { heading: 'System', rows: all.filter((c) => c.system) }] }
}
