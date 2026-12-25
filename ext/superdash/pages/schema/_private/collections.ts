// The app's collections as an export has them.

/** Without the dates, which differ in every app. */
export function strip(c: any): any {
  delete c.created
  delete c.updated
  return c
}
/** Every collection, without the OAuth2 providers, which belong to this app. */
export const all = (ctx: pages.Context): any[] => ctx.pb().collections.getFullList().map((c: any) => {
  delete c.oauth2?.providers
  return strip(c)
})

const types = ['auth', 'base', 'view']
const last = (c: any) => (c.system || c.name[0] === '_' ? 1 : 0)
/** By name, the system ones last. */
export const byName = (list: any[]) => list.sort((a, b) => last(a) - last(b) || (a.name < b.name ? -1 : 1))
/** By type and then name, the order PocketBase exports in. */
export const byType = (list: any[]) => byName(list).sort((a, b) => types.indexOf(a.type) - types.indexOf(b.type))
