// Limits as text, and who they can be for.
import { count, num } from 'api'
import { kindLabel, money, type Limit } from './llm'

export const metrics = [{ value: 'cost', label: 'US dollars' }, { value: 'output', label: 'Output tokens' }, { value: 'input', label: 'Input tokens' }, { value: 'calls', label: 'Calls' }]
export const windows = [{ value: 'day', label: 'A day (UTC)' }, { value: 'month', label: 'A month (UTC)' }]

// What a group says about itself: none without a limit, about with one. Guests also have off and some, for when no limit
// for all of them together counts every call.
type Group = { title: string; none: string; about: string; off?: string; some?: string; scopes: { value: string; label: string; prefix: string }[] }
export const groups: Group[] = [
  { title: 'The whole app', none: 'No limit: the app can spend any amount.', about: "Every call counts, whoever it's for.", scopes: [{ value: 'app', label: 'The whole app', prefix: '' }] },
  { title: 'Signed-in users', none: "No limit of their own. Only the whole app's limits count their calls.", about: 'Each user has the same limit, apart from the others.', scopes: [{ value: 'user', label: 'Each signed-in user', prefix: 'Each user: ' }] },
  { title: 'Guests', none: '', about: "People who aren't signed in.", off: "Off: guests' calls are refused until you set a limit for all of them together.",
    some: 'These limits count only some kinds or models. Guests\' other calls are refused.', scopes: [
      { value: 'guests', label: 'All guests together', prefix: 'All guests together: ' },
      { value: 'guest', label: 'Each guest', prefix: 'Each guest: ' },
    ] },
]
export const groupOf = (scope: string) => groups.find((g) => g.scopes.some((s) => s.value === scope))

/** An amount in a limit's metric: $0.10, 200,000 output tokens, 1 call. */
export const amount = (l: Limit, n: number) => (l.metric === 'cost' ? money(n) : count(n, { output: 'output token', input: 'input token', calls: 'call' }[l.metric]!))

// A limit's own dollars, with every digit it has: $0.015, not $0.02.
function exact(usd: number): string {
  const [whole, part = ''] = String(usd).split('.')
  return `$${num(Number(whole))}.${part.padEnd(2, '0')}`
}

/** A limit in words: "$0.10 a day", "Each guest: 20 calls a month, only Video". */
export const words = (l: Limit) =>
  groupOf(l.scope)!.scopes.find((s) => s.value === l.scope)!.prefix +
  `${l.metric === 'cost' ? exact(l.amount) : amount(l, l.amount)} ${l.window === 'day' ? 'a day' : 'a month'}${l.model && `, only ${l.model}`}${l.kind && `, only ${kindLabel(l.kind)}`}`
