// Adds or changes one OAuth2 provider. The API takes the whole list; one sent with only its name stays as it is.
import { print } from 'api'
import { api, collection, href } from '../../../_private/records'
import { above, accounts, save, superusers } from '../../../_private/signin'
import { fields, known, provider, start } from '../../../_private/providers'

const host = (url?: string) => /^\w+:\/\/([^/?#]+)/.exec(url ?? '')?.[1]

/** What to ask before an OIDC provider with linked accounts is pointed at another server: their ids there may be someone else's here. */
function moved(ctx: pages.Context, c: { id: string }, name: string, before: string, after: string) {
  const from = host(before), to = host(after)
  if (!/^oidc\d?$/.test(name) || !from || !to || from === to) return
  const filter = ctx.pb().filter('collectionRef={:c} && provider={:name}', { c: c.id, name })
  const linked = api(ctx, collection(ctx, '_externalAuths')).getList(1, 1, { filter }).totalItems
  return linked ? { from, to, linked, filter } : undefined
}

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const name = ctx.params.provider, all: any[] = coll.oauth2.providers
    const i = all.findIndex((p) => p.name === name), its = known(ctx).find((k) => k.name === name)
    if (c.name === superusers || (i < 0 && !its)) throw ctx.httpError(404)
    const hasSecret = [...ctx.app.findCollectionByNameOrId(c.id).oauth2.providers].some((p: any) => p.name === name && !!p.clientSecret)
    const others = all.filter((p) => p.name !== name)
    const form = fields(name, others, hasSecret)
    const now = start(name, all[i], (i < 0 ? others.at(-1) : all[i - 1])?.name ?? '', hasSecret, form)
    ctx.meta('title', all[i]?.displayName || its?.displayName || name)
    return { parents: above(c), c, coll, name, isNew: i < 0, others, fields: form, values: now, was: print(now), errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { c, coll, name, isNew, others, fields, values: now } = ctx.data
    let list: any[] = coll.oauth2.providers
    const { saved, ...again } = save(ctx, fields, {
      now, coll: () => ({ ...coll, oauth2: { providers: list } }),
      own: (path) => path.replace(`oauth2.providers.${list.findIndex((p) => p.name === name)}.`, ''),
    }, (change, all) => {
      const move = isNew ? undefined : moved(ctx, c, name, now.authURL, all.authURL)
      if (move && ctx.req.event.request.postFormValue('confirm') !== print(move)) return { move: { ...move, confirm: print(move), secret: !!all.clientSecret }, values: { ...all, clientSecret: '' } }
      const mine = provider(ctx, name, isNew, change, all)
      list = others.map((p: any) => ({ name: p.name }))
      list.splice(others.findIndex((p: any) => p.name === all.after) + 1, 0, mine)
      return ctx.pb().collections.update(c.id, { oauth2: { providers: list, ...(others.length || !isNew ? {} : { enabled: true }) } })
    })
    if (saved?.move) return saved
    if (saved) return ctx.res.redirect(href(c, 'sign-in'), { status: 303, flash: isNew ? `Added ${name}.` : 'Saved.' })
    if ('privateKey' in again.values) again.values.privateKey = '' // never sent back to the page
    return again
  },
} satisfies pages.Handlers
