// Rate limit rules: the order they apply in, and the labels PocketBase knows.

export type Rule = { label: string; maxRequests: number | string; duration: number | string; audience: string }

export const newRule: Rule = { label: '', maxRequests: 200, duration: 3, audience: '' }
export const audiences = [['', 'Everyone'], ['@guest', 'Guests'], ['@auth', 'Signed-in users']]

const path = (label: string) => label.includes('/') && !label.includes(':')
const prefix = (label: string) => path(label) && label.endsWith('/')
const rank = (label: string) =>
  path(label) ? (label.includes(' /') ? 10 : 0) + (prefix(label) ? 0 : 5) : label.startsWith('*') ? 1005 : 1010

/** Puts the rules in the order PocketBase looks them up in: of two prefixes the first that fits wins, so the longer goes first. */
export const sort = (rules: Rule[]) =>
  rules.sort((a, b) => rank(b.label) - rank(a.label) || (prefix(a.label) && prefix(b.label) ? b.label.length - a.label.length : 0))

const auth = [
  'listAuthMethods', 'authRefresh', 'auth', 'authWithPassword', 'authWithOAuth2', 'authWithOTP', 'requestOTP', 'requestPasswordReset',
  'confirmPasswordReset', 'requestVerification', 'confirmVerification', 'requestEmailChange', 'confirmEmailChange',
]
export const actions = ['list', 'view', 'create', 'update', 'delete', 'file', ...auth]

/** Labels to suggest: each collection's actions, then those of every collection. */
export function labels(ctx: pages.Context): string[] {
  const own = ctx.pb().collections.getFullList().filter((c: any) => !c.system).flatMap((c: any) => [
    'list', 'view',
    ...(c.type === 'view' ? [] : ['create', 'update', 'delete']),
    ...(c.type === 'auth' ? auth : []),
    ...(c.fields.some((f: any) => f.type === 'file') ? ['file'] : []),
  ].map((action) => `${c.name}:${action}`))
  return [...own, ...actions.map((a) => '*:' + a)]
}
