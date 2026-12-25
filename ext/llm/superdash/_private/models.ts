// A model's prices as text. They come in the llm contracts' units, and each is shown in its kind's own: text for a million
// tokens, audio for a minute, pictures for a picture or megapixel.
type Price = { unit: string; usd: number; source: string; calls?: number }
export type Model = { id: string; name?: string; description?: string; size?: string; features?: string[]; languages?: string[]; reasoning?: boolean; contextTokens?: number; prices?: Price[] }

// Dollars, with as many digits as a small price needs.
function usd(n: number): string {
  if (n >= 1) return '$' + n.toFixed(2)
  if (n >= 0.01) return '$' + n.toFixed(3)
  return '$' + Number(n.toPrecision(2))
}

const per: { [unit: string]: [number, string] } = { second: [60, 'min'], image: [1, 'picture'], request: [1, 'call'] }
function one(p: Price): string {
  const [times, unit] = per[p.unit] ?? [1, p.unit]
  return `${usd(p.usd * times)}/${unit}`
}

const listed = (m: Model, unit: string) => m.prices?.find((p) => p.unit === unit && p.source !== 'measured')
const measured = (m: Model) => m.prices?.find((p) => p.source === 'measured')
const tokens = ['1M input tokens', '1M output tokens', '1M cached input tokens']

/** A model's prices, a line each: the provider's own, then what this app's calls were billed. */
export function prices(m: Model): { source: 'listed' | 'measured'; text: string }[] {
  const out: { source: 'listed' | 'measured'; text: string }[] = []
  const input = listed(m, tokens[0]), output = listed(m, tokens[1]), billed = measured(m)
  if (input || output) out.push({ source: 'listed', text: [input && `${usd(input.usd)} in`, output && `${usd(output.usd)} out`].filter(Boolean).join(' · ') + ' per 1M tokens' })
  for (const p of m.prices ?? []) if (p.source !== 'measured' && !tokens.includes(p.unit)) out.push({ source: 'listed', text: one(p) })
  if (billed) out.push({ source: 'measured', text: `${one(billed)} over ${billed.calls} call${billed.calls === 1 ? '' : 's'}` })
  return out
}

// Sorts a kind's models by price: what the main meter costs, listed or else measured. Tokens are mixed three in to one
// out, since a typical call reads more than it writes. One without a price goes last.
function rank(m: Model): number {
  const input = listed(m, tokens[0]), output = listed(m, tokens[1])
  if (input && output) return (3 * input.usd + output.usd) / 4
  for (const unit of [tokens[1], tokens[0], 'second', 'image', 'megapixel', '1K characters', 'request']) {
    const p = listed(m, unit)
    if (p) return p.usd
  }
  return measured(m)?.usd ?? Infinity
}

/** What a model is called: its name, or else its id without the provider. */
export const label = (m: Model) => m.name || m.id.slice(m.id.indexOf('/') + 1)

export function find(models: Model[], search: string, sort: string): Model[] {
  const q = search.toLowerCase()
  const found = models.filter((m) => [m.id, m.name, m.description, m.size, ...(m.features ?? [])].some((s) => s?.toLowerCase().includes(q)))
  const order = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0)
  if (sort === 'name') return found.sort((a, b) => order(label(a).toLowerCase(), label(b).toLowerCase()))
  const ranks = new Map(found.map((m) => [m.id, rank(m)]))
  return found.sort((a, b) => {
    const x = ranks.get(a.id)!, y = ranks.get(b.id)!
    return x === y ? order(a.id, b.id) : x < y ? -1 : 1
  })
}
