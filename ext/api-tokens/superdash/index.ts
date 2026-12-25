// Every API token, with who owns it, what it can do and when it was last used.
import { named, scopes, tokens } from './_private/tokens'

export const load = (ctx: pages.Context) => {
  const all = scopes(ctx).scopes
  return { tokens: tokens(ctx).map((t) => ({ ...t, can: t.scopes.map((s) => ({ scope: s, title: named(all, s) })) })) }
}
