// Adds a provider, or edits the one named in the address. Its type is chosen first, on a page of its own (?type=), since
// the rest of the form follows from it.
import { meanwhile, refused } from 'api'
import { read, type Input } from 'inputs'
import { providerPrint, save, saved, test, typeOf, type Provider, type Saved, type Type } from './llm'

const at = '/_/llm/providers'

// The type's suggested name, with a number when another provider has it.
function freeName({ providers }: Saved, type: Type, self?: Provider): string {
  let name = type.name
  for (let n = 2; providers.some((p) => p !== self && p.name === name); n++) name = type.name + n
  return name
}

// less marks one that few people set: it's under More options.
function fields(type: Type, old?: Provider): (Input & { less?: boolean })[] {
  const keep = old?.keySet ? 'Leave it empty to keep the saved one. If you change the name, type, endpoint or account, enter the key again.' : ''
  return [
    { key: 'name', label: 'Name', type: 'text', required: true, help: 'What calls put before the slash to name a model: name/model.' },
    type.account
      ? { key: 'account', label: 'Account ID', type: 'text', help: "In your Cloudflare dashboard's URL, or under Account home." }
      : { key: 'endpoint', label: 'Endpoint', type: 'url', placeholder: type.endpoint, help: `Leave it empty for ${type.endpoint}. Include the version path, like /v1.`, less: type.type !== 'openai' },
    { key: 'key', label: type.account ? 'API token' : 'API key', type: 'secret', placeholder: old?.keySet ? old.keyHint : '', help: [type.account && 'A token with Workers AI permission.', keep].filter(Boolean).join(' ') },
  ]
}

export default {
  load(ctx) {
    const now = saved(ctx), name = ctx.params.name
    const old = now.providers.find((p) => p.name === name)
    if (name && !old && ctx.req.method === 'GET') throw ctx.httpError(404)
    // the form says its type too, for when someone else removed the provider meanwhile
    const type = typeOf(now, ctx.req.query('type') ?? old?.type ?? ctx.req.event.request.postFormValue('type'))
    ctx.meta('title', name || (type ? `Add ${type.title}` : 'Add provider'))
    const parents = [{ label: 'Providers', href: at }]
    if (!type) return { parents, types: now.types }
    const same = old?.type === type.type // another type is another place, with a key of its own
    const suggested = !old || old.name.replace(/\d+$/, '') === typeOf(now, old.type)?.name
    const values = { endpoint: '', account: '', ...(same ? old : {}), type: type.type, name: !same && suggested ? freeName(now, type, old) : old!.name, key: '', keySet: false } // no box to remove it: a provider without a key is one at another place
    return { parents, now, old, type, fields: fields(type, same ? old : undefined), values, was: old && providerPrint(old), errors: {}, problem: '' }
  },
  post(ctx) {
    const { now, old, type, was } = ctx.data
    if (!type) throw ctx.httpError(400)
    const { values } = read(ctx, ctx.data.fields, ctx.data.values)
    const again = (more: any) => ({ values: { ...values, key: '' }, errors: values.key ? { key: 'Enter it again: what you type here is never sent back to the page.' } : {}, ...more })
    const form = ctx.req.event.request
    if (form.postFormValue('action') === 'test') {
      const kept = old?.keySet && ['name', 'type', 'endpoint', 'account'].every((k) => values[k] === old[k])
      return again({ result: test(ctx, { ...values, keySet: kept }) })
    }
    const refuse = (problem: string) => (ctx.res.status(400), again({ problem }))
    if (ctx.params.name && !old) return refuse('This provider was removed or renamed somewhere else since you opened it.')
    if (old && form.postFormValue('was') !== was) return refuse(meanwhile)
    try {
      const next = save(ctx, { ...now, providers: old ? now.providers.map((p: Provider) => (p === old ? values : p)) : [...now.providers, values] })
      const lost = old?.keySet && !next.providers.find((p) => p.name === values.name)!.keySet
      return ctx.res.redirect(at, { status: 303, flash: lost ? `Saved. ${values.name} has no key now: the old one was only for where it was before.` : old ? `Saved ${values.name}.` : `Added ${values.name}.` })
    } catch (e) {
      return refuse(refused(e).problem)
    }
  },
} satisfies pages.Handlers
