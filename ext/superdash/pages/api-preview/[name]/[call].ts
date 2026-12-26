// One call of a collection's API: who can make it, code, parameters and answers.
import { tabs } from '../../collections/_private/schema'
import { at, collection, groups, languages } from '../_private/calls'

export const load = (ctx: pages.Context) => {
  const c = collection(ctx)
  const all = groups(c)
  const found = all.flatMap((g) => g.calls).find((x) => x.slug === ctx.params.call)
  if (!found || found.off) throw ctx.httpError(404)
  const asked = ctx.req.query('code')
  const lang = languages.find((l) => l.slug === asked) ?? languages[0]
  // 127.0.0.1 as in PocketBase's own dashboard: some clients can't reach the app at localhost
  const url = ctx.req.url.origin.replace('//localhost', '//127.0.0.1')
  ctx.meta('title', c.name)
  return {
    parents: [{ label: 'Collections', href: '/_/collections/' }], tabs: tabs(ctx, { name: c.name, auth: c.type === 'auth' }, 'API'),
    c, groups: all, current: found, lang, languages, url, call: found.about({ ctx, c, name: c.name, url }),
    href: (call: string, code = asked) => at(c.name, call, code),
  }
}
