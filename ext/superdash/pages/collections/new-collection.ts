// Adds a collection, starting from another one's fields and rules with ?from=<id>. A collection's name can't have a -, so
// this address is never one's.
import { collection, crumbs, href } from './_private/records'
import { full, others, refused, rulesOf, tryQuery } from './_private/schema'

const kinds = ['base', 'auth', 'view']

function copied(coll: any, name: string) {
  const copy: any = { type: coll.type, name, fields: coll.fields.map(({ id, ...f }: any) => f), viewQuery: coll.viewQuery }
  for (const r of rulesOf(coll)) copy[r.name] = coll[r.name]
  copy.indexes = coll.indexes.map((sql: string) => sql.replace(/(INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?)(.+?)(\s+ON\s)/is, (_, a, __, b) => `${a}\`idx_${$security.randomString(10)}\`${b}`))
  if (coll.type === 'auth') {
    for (const k of ['passwordAuth', 'mfa', 'otp', 'authAlert', 'verificationTemplate', 'resetPasswordTemplate', 'confirmEmailChangeTemplate']) copy[k] = coll[k]
  }
  return copy
}

export default {
  load(ctx) {
    const from = ctx.req.query('from')
    const source = from ? full(ctx, collection(ctx, from)) : undefined
    ctx.meta('title', source ? `Duplicate ${source.name}` : 'New collection')
    return { parents: crumbs(), source, name: source ? source.name + '_copy' : '', type: source?.type ?? 'base', query: '', dates: true, errors: {}, more: [], problem: '' }
  },
  post(ctx) {
    const { source } = ctx.data
    const body = ctx.req.body()
    const name = (body.name ?? '').trim(), type = kinds.includes(body.type) ? body.type : 'base', query = (body.query ?? '').replace(/\r\n?/g, '\n'), dates = body.dates === 'on'
    if (body.action === 'try' && !source) return { name, type, query, dates, tried: tryQuery(ctx, query) }
    const added: any = source ? copied(source, name) : { name, type }
    if (!source && type === 'view') added.viewQuery = query
    try {
      const saved = ctx.pb().collections.create(added)
      if (!source && type !== 'view' && dates) {
        const has = (n: string) => saved.fields.some((f: any) => f.name === n)
        const more = [{ name: 'created', onCreate: true }, { name: 'updated', onCreate: true, onUpdate: true }].filter((f) => !has(f.name)).map((f) => ({ type: 'autodate', ...f }))
        if (more.length) ctx.pb().collections.update(saved.id, { fields: [...saved.fields, ...more] })
      }
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { name, type, query, dates, problem, errors, more: others({ fields: added.fields ?? [], indexes: added.indexes ?? [] }, Object.fromEntries(Object.entries(errors).filter(([k]) => k !== 'name' && k !== 'viewQuery'))) }
    }
    return ctx.res.redirect(href({ name }, 'schema'), { status: 303, flash: `Added ${name}.` })
  },
} satisfies pages.Handlers
