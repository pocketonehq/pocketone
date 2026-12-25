// Every collection, to choose whose API to look at.
import { at } from './_private/calls'

export const load = (ctx: pages.Context) => {
  const all = [...ctx.app.findAllCollections()].sort((a, b) => (a.name < b.name ? -1 : 1))
  const code = ctx.req.query('code')
  return { href: (c: { name: string }) => at(c.name, '', code), groups: [{ rows: all.filter((c) => !c.system) }, { heading: 'System', rows: all.filter((c) => c.system) }] }
}
