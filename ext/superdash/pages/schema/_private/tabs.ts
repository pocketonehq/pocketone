// The ways to look at the overview: the diagram, and each API rule of every collection side by side.
// All of them show the system collections or leave them out.
import { rules, rulesOf } from '../../collections/_private/schema'

export const kinds = [
  ...rules.map((r) => ({ ...r, has: (c: any) => rulesOf(c).includes(r), of: (c: any) => c[r.name] })),
  { name: 'mfaRule', label: 'Second step (MFA)', help: 'Decides which accounts need a second step to sign in.', anyone: 'Every account', nobody: '', has: (c: any) => c.type === 'auth' && c.mfa.enabled, of: (c: any) => c.mfa.rule },
]
export const system = (ctx: pages.Context): string => (ctx.req.query('system') ? '1' : '')
/** rule is the kind on this page; without one it's the diagram. */
export function views(ctx: pages.Context, rule?: (typeof kinds)[number]) {
  const href = (path: string, ...query: string[]) => {
    const q = [...query, ...(system(ctx) ? ['system=1'] : [])]
    return '/_/schema/' + path + (q.length ? '?' + q.join('&') : '')
  }
  return [
    { label: 'Fields and relations', href: href('diagram'), current: !rule },
    ...kinds.map((k, i) => ({ label: k.label + ' rule', href: href('diagram/rules', ...(i ? ['rule=' + k.name] : [])), current: k === rule })),
  ]
}
