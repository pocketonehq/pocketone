// What the pages share: the saved providers and limits (llm's settings/v1 section), changing one of them, and how kinds
// and dollars read.
import { print, refused } from 'api'

const api = '/api/_c/settings/v1'

export type Provider = { name: string; type: string; endpoint: string; account: string; key: string; keySet?: boolean; keyHint?: string }
export type Limit = { scope: string; window: string; metric: string; amount: number; kind: string; model: string; used?: number }
export type Type = { type: string; title: string; name: string; endpoint?: string; account?: boolean; about: string }
export type Saved = { providers: Provider[]; limits: Limit[]; types: Type[]; kinds: string[] }

// What's left out of the JSON when it's empty is '' here. A saved key never comes back, so it's '' too, which keeps it.
const provider = (p: any): Provider => ({ endpoint: '', account: '', key: '', ...p })
const limit = (l: any): Limit => ({ kind: '', model: '', ...l })
const view = (v: any): Saved => ({ ...v, providers: v.providers.map(provider), limits: v.limits.map(limit) })

const sentProvider = ({ name, type, endpoint, account, key }: Provider) => ({ name, type, endpoint, account, key })
const sentLimit = ({ scope, window, metric, amount, kind, model }: Limit) => ({ scope, window, metric, amount, kind, model })

export const saved = (ctx: pages.Context): Saved => view(ctx.pb().send(api + '/get', { query: { extension: 'llm' } }).values)

export const save = (ctx: pages.Context, { providers, limits }: Saved): Saved =>
  view(ctx.pb().send(api + '/save', { method: 'POST', body: { extension: 'llm', values: { providers: providers.map(sentProvider), limits: limits.map(sentLimit) } } }).values)

/** Asks a provider whether its key works. Without a key, the saved one. */
export function test(ctx: pages.Context, p: Provider): { ok: boolean; message: string } {
  try {
    const { ok, message } = ctx.pb().send(api + '/test', { method: 'POST', body: { extension: 'llm', values: { providers: [sentProvider(p)] } } })
    return { ok, message: ok ? (p.key || p.keySet ? 'The provider answered with this key.' : 'The provider answered.') : message }
  } catch (e) {
    return { ok: false, message: refused(e).problem }
  }
}

export const providerPrint = (p: Provider) => print([p.name, p.type, p.endpoint, p.account, p.keyHint ?? ''])
/** A limit has no id, so its address is made of what it says. */
export const limitId = (l: Limit) => print(sentLimit(l))

export const typeOf = (s: Saved, type: string) => s.types.find((t) => t.type === type)

export const kindLabels: { [kind: string]: string } = {
  text: 'Text', image: 'Pictures', speech: 'Speech', transcribe: 'Transcription', align: 'Word timing', music: 'Music', video: 'Video', embed: 'Embeddings',
}
export const kindLabel = (kind: string) => kindLabels[kind] ?? kind

export const money = (usd: number) => '$' + usd.toFixed(usd && usd < 0.01 ? 4 : 2)
