// What the log pages share. Logs are read through PocketBase's logs API.

import { cut } from 'api'

export type Log = { id: string; created: string; level: number; message: string; data: { [key: string]: any } }

export const parents = [{ label: 'Logs', href: '/_/logs/' }]
export const href = (log: Log) => '/_/logs/' + encodeURIComponent(log.id)

const names: { [level: number]: string } = { [-4]: 'DEBUG', 0: 'INFO', 4: 'WARN', 8: 'ERROR' }
export const level = (n: number) => `${names[n] ?? 'UNKN'} (${n})`

/** A level as the list has it. */
export const short = (n: number) => names[n] ?? String(n)

/** Conditions of a filter as one; empty ones are left out. */
export const all = (...conditions: string[]) => conditions.filter(Boolean).map((c) => `(${c})`).join('&&')

/** A search as a filter: a filter as it is, and plain words as text to find in the level, message or data. */
export function search(ctx: pages.Context, q: string): string {
  if (!q || /[=~<>]/.test(q)) return q
  const words = q.replace(/^["'`]|["'`]$/g, '')
  return ['level', 'message', 'data'].map((f) => ctx.pb().filter(`${f}?~{:words}`, { words })).join('||')
}

const first = ['execTime', 'type', 'auth', 'authId', 'status', 'method', 'url', 'referer', 'remoteIP', 'userIP', 'userAgent', 'error', 'details']

/** An entry's data as text, the usual keys first. */
export function details({ data }: Log): { key: string; text: string; code: boolean }[] {
  const keys = [...first.filter((k) => k in data), ...Object.keys(data).filter((k) => !first.includes(k))]
  return keys.map((key) => ({ key, text: text(key, data[key], 2), code: isObject(data[key]) }))
}

/** The few that tell entries apart, as the line the list has. */
export function preview({ data }: Log, host: string): string {
  const named = (k: string) => `${k}: ${text(k, data[k])}`
  const last = ['error', 'details'].filter((k) => data[k]).map(named)
  const parts = data.type === 'request'
    ? [data.status, 'execTime' in data && Math.round(data.execTime * 10) / 10 + ' ms', data.auth && [data.auth, data.authId].filter(Boolean).join(' '), data.userIP, ...last, data.referer && !data.referer.includes(host) && named('referer')]
    : [...last, ...Object.keys(data).filter((k) => !['error', 'details', '__pb_truncated__'].includes(k)).slice(0, 6).map(named)]
  return parts.filter(Boolean).map((p) => cut(String(p), 120)).join(' · ')
}

const isObject = (v: any) => v !== null && typeof v === 'object'
const text = (key: string, v: any, indent?: number): string =>
  key === 'execTime' ? v + 'ms' : isObject(v) ? JSON.stringify(v, null, indent) : String(v ?? '')
