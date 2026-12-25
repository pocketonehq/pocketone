// OAuth2 providers and the options each has.
import type { Input } from 'inputs'
import { values } from './signin'

export type Known = { name: string; displayName: string; logo: string }

/** Every provider PocketBase has. */
export const known = (ctx: pages.Context): Known[] => ctx.pb().send('/api/collections/meta/oauth2-providers', {})
export const logo = (p: Known) => (p.logo ? 'data:image/svg+xml,' + encodeURIComponent(p.logo) : '')

const endpoints = (required: boolean): Input[] => [
  { key: 'authURL', label: 'Auth URL', type: 'url', required },
  { key: 'tokenURL', label: 'Token URL', type: 'url', required },
  { key: 'userInfoURL', label: 'User info URL', type: 'url', required },
]
const selfHosted: Input[] = [{ key: '', label: 'Your own server', type: 'heading', help: 'Leave these empty to use the public one.' }, ...endpoints(false)]

const oidc: Input[] = [
  { key: 'displayName', label: 'Display name', type: 'text', required: true },
  ...endpoints(true).slice(0, 2),
  { key: 'userInfoURL', label: 'User info URL', type: 'url', help: 'Leave it empty to read the account from the ID token.' },
  { key: 'extra.jwksURL', label: 'JWKS verification URL', type: 'url', help: "Where the provider's public keys are, to check the ID token with. Optional, and only used without a user info URL." },
  { key: 'extra.issuers', label: 'Issuers', type: 'lines', help: "The values the ID token's iss may have, one on each line. Optional, and only used without a user info URL." },
  { key: 'pkce', label: 'Use PKCE', type: 'bool', help: "Turn it off only if the provider refuses it. Most that don't support it ignore it." },
]

const microsoft = 'https://login.microsoftonline.com/YOUR_DIRECTORY_TENANT_ID/oauth2/v2.0/'
const maxDuration = 15777000 // about six months, which is Apple's limit

const options: { [provider: string]: Input[] } = {
  apple: [
    { key: '', label: 'Make the secret from your key', type: 'heading', help: "Fill these in instead of the client secret. The key isn't stored." },
    { key: 'teamId', label: 'Team ID', type: 'text' },
    { key: 'keyId', label: 'Key ID', type: 'text' },
    { key: 'privateKey', label: 'Private key', type: 'code', placeholder: '-----BEGIN PRIVATE KEY-----' },
    { key: 'duration', label: 'Seconds the secret works', type: 'number', min: 1, max: maxDuration, help: `At most ${maxDuration}, about 6 months. Make a new one before it ends.` },
  ],
  gitea: selfHosted,
  gitlab: selfHosted,
  lark: [{ key: 'site', label: 'Site', type: 'select', options: [{ value: 'feishu.cn', label: 'Feishu (China)' }, { value: 'larksuite.com', label: 'Lark (International)' }],
    help: "An account is linked by the Lark user's Union ID." }],
  mailcow: [{ key: '', label: 'Your server', type: 'heading' }, ...endpoints(true)],
  microsoft: [
    { key: 'authURL', label: 'Auth URL', type: 'url', required: true, help: `Such as ${microsoft}authorize` },
    { key: 'tokenURL', label: 'Token URL', type: 'url', required: true, help: `Such as ${microsoft}token` },
    { key: 'extra.idTokenEmailClaim', label: 'Take the email from', type: 'select', options: [
      { value: '', label: 'mail in the Graph API (default)' },
      { value: 'email', label: 'email in the ID token' },
      { value: 'email_and_xms_edov', label: 'email in the ID token, when xms_edov says its domain is verified' },
      { value: 'verified_primary_email', label: 'verified_primary_email in the ID token' },
      { value: 'any_verified', label: 'verified_primary_email, or else email with xms_edov' },
    ], help: "The Graph API's mail is safe when you control the tenant. Microsoft fills in email only when it's verified, unless the app is set up otherwise. The app needs the User.Read scope, and openid for anything from the ID token. Your tenant may have to allow optional claims such as email." },
  ],
  oidc, oidc2: oidc, oidc3: oidc,
}

/** The form for a provider. others: the ones already there, which it can go after. */
export const fields = (name: string, others: { name: string }[], hasSecret: boolean): Input[] => [
  { key: 'clientId', label: 'Client ID', type: 'text', required: true },
  { key: 'clientSecret', label: 'Client secret', type: 'secret', required: name !== 'apple' || hasSecret },
  ...(options[name] ?? []),
  ...(others.length ? [{ key: 'after', label: 'Place', type: 'select', options: [{ value: '', label: 'First' }, ...others.map((p) => ({ value: p.name, label: `After ${p.name}` }))] } as Input] : []),
]

const site = (domain: string) => ({
  authURL: `https://accounts.${domain}/open-apis/authen/v1/authorize`,
  tokenURL: `https://open.${domain}/open-apis/authen/v2/oauth/token`,
  userInfoURL: `https://open.${domain}/open-apis/authen/v1/user_info`,
})

/** The form's values for a saved provider, or for a new one. */
export function start(name: string, saved: any, after: string, hasSecret: boolean, form: Input[]) {
  const all = values({ displayName: 'OIDC', duration: maxDuration, ...saved, pkce: saved?.pkce ?? true }, form)
  if ('site' in all) all.site = saved?.authURL?.includes('larksuite.com') ? 'larksuite.com' : 'feishu.cn'
  if ('after' in all) all.after = after
  return { ...all, clientSecretSet: hasSecret }
}

/** The provider as it's sent: what changed, and everything for a new one. */
export function provider(ctx: pages.Context, name: string, isNew: boolean, change: any, all: any) {
  const { teamId, keyId, privateKey, duration, after, site: domain, clientSecretSet, ...options } = change
  if (isNew && 'pkce' in all) Object.assign(options, { pkce: all.pkce, displayName: all.displayName })
  if (all.site) Object.assign(options, site(all.site))
  if (privateKey) options.clientSecret = ctx.pb().settings.generateAppleClientSecret(all.clientId, all.teamId, all.keyId, all.privateKey.trim(), all.duration).secret
  return { name, ...options }
}
