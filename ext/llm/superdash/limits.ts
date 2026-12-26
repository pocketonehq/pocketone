// The limits every call passes before it reaches a provider, by whom they're for.
import { limitId, saved, type Limit } from './_private/llm'
import { amount, groups, words } from './_private/limits'

function line(l: Limit) {
  const all = { id: limitId(l), words: words(l) }
  if (!l.amount) return { ...all, full: true, said: 'Refuses every call it counts.' }
  if (l.used === undefined) return all // a limit on each user or guest has a use for each of them
  const day = l.window === 'day', full = l.used >= l.amount
  return { ...all, full, share: Math.min(l.used / l.amount, 1), said: `${amount(l, l.used)} used ${day ? 'today' : 'this month'}` +
    (full ? `. Calls are refused until ${day ? '00:00 UTC' : 'the 1st (UTC)'}.` : `, ${amount(l, l.amount - l.used)} left.`) }
}

export const load = (ctx: pages.Context) => {
  const { limits } = saved(ctx)
  return {
    groups: groups.map((g) => {
      const own = limits.filter((l) => g.scopes.some((s) => s.value === l.scope))
      // guest calls are refused unless a limit for all guests together counts them
      const guests = g.title === 'Guests', caps = own.filter((l) => l.scope === 'guests')
      const off = guests && !caps.length
      const some = guests && !off && caps.every((l) => l.kind || l.model)
      return { title: g.title, lines: own.map(line), off, says: off ? g.off : some ? g.some : own.length ? g.about : g.none,
        add: '/_/llm/limits/new?scope=' + (guests && !off ? 'guest' : g.scopes[0].value) }
    }),
  }
}
