// Every collection's API rules, to compare them. They're changed on a collection's own Rules tab.
import { rules, rulesOf } from '../../collections/_private/schema'
import { all, byName } from '../_private/collections'
import { system, views } from '../_private/tabs'

const mfa = { name: 'mfaRule', label: 'Second step (MFA)', help: 'Decides which accounts need a second step to sign in.', anyone: 'Every account' }

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Rules')
  const list = byName(all(ctx)).filter((c) => system(ctx) || !c.system)
  // no rule: the collection doesn't have this one
  const row = (c: any, kinds: typeof rules) => ({ c, cells: kinds.map((kind) => (rulesOf(c).includes(kind) ? { kind, rule: c[kind.name] } : {})) })
  const records = rules.filter((r) => !r.auth), accounts = rules.filter((r) => r.auth)
  return {
    tabs: views(ctx, 'diagram/rules'),
    system: system(ctx),
    records: { kinds: records, rows: list.map((c) => row(c, records)) },
    accounts: {
      kinds: [...accounts, mfa],
      rows: list.filter((c) => c.type === 'auth').map((c) => ({ c, cells: [...row(c, accounts).cells, c.mfa.enabled ? { kind: mfa, rule: c.mfa.rule } : { off: true }] })),
    },
  }
}
