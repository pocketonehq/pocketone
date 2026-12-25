// One API rule of every collection that has it, side by side.
import { rules, rulesOf } from '../../collections/_private/schema'
import { all, byName } from '../_private/collections'
import { system, tabs } from '../_private/tabs'

const kinds = [
  ...rules.map((r) => ({ ...r, has: (c: any) => rulesOf(c).includes(r), of: (c: any) => c[r.name] })),
  { name: 'mfaRule', label: 'Second step (MFA)', help: 'Which accounts need a second step to sign in.', anyone: 'Every account', nobody: '', has: (c: any) => c.type === 'auth' && c.mfa.enabled, of: (c: any) => c.mfa.rule },
]

export const load = (ctx: pages.Context) => {
  const kind = kinds.find((k) => k.name === ctx.req.query('rule')) ?? kinds[0]
  ctx.meta('title', 'Rules')
  return { parents: [{ label: 'Diagram', href: '/_/schema/diagram' }], tabs: tabs(ctx, 'Rules'), system: system(ctx), kinds, kind,
    rows: byName(all(ctx)).filter((c) => (system(ctx) || !c.system) && kind.has(c)).map((c) => ({ c, rule: kind.of(c) })) }
}
