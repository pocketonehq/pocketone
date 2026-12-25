// What every plugin's pages share: what PocketBase answered, conflicts, and numbers and dates as text.
//   import { refused, meanwhile, print } from 'api'

/** Tells whether something changed while a form was open: the form sends back the one it was shown with. */
export const print = (v: any): string => $security.sha256(JSON.stringify(v ?? null)).slice(0, 16)
export const meanwhile = 'Someone else changed this while you had it open. Save again to replace theirs with this.'

/** What the API said when it refused a change, with errors by path, such as smtp.host. Anything but a 4xx is thrown on. */
export function refused(e: any): { problem: string; errors: { [path: string]: string } } {
  if (!(e.status >= 400 && e.status < 500)) throw e
  const errors: { [path: string]: string } = {}
  const walk = (v: any, path: string) => {
    if (typeof v?.message === 'string' && typeof v.code === 'string') errors[path] = v.message
    else if (v && typeof v === 'object') for (const k of Object.keys(v)) walk(v[k], path ? `${path}.${k}` : k)
  }
  walk(e.response?.data, '')
  return { problem: e.response?.message || 'PocketBase refused this.', errors }
}

export function cut(s: string, max = 120): string {
  const chars = [...s]
  return chars.length > max ? chars.slice(0, max).join('') + '…' : s
}

/** 1234567 as 1,234,567. */
export const num = (n: number): string => {
  const [whole, part] = String(n).split('.')
  return whole.replace(/\B(?=(\d{3})+$)/g, ',') + (part ? '.' + part : '')
}
/** 1 record, 2 records. */
export const count = (n: number, one: string, more = one + 's'): string => `${num(n)} ${n === 1 ? one : more}`
/** A size: 1.5 MB. */
export function size(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  while (bytes >= 1024 && i < units.length - 1) { bytes /= 1024; i++ }
  return `${i ? Math.round(bytes * 10) / 10 : bytes} ${units[i]}`
}
/** A date as PocketBase has it, without the fraction of a second. In UTC, like every date in the dashboard. */
export const date = (d: any): string => (d ? String(d).replace('T', ' ').slice(0, 19) : '')

/** The page's address with some of its query changed; an empty value goes. */
export function link(ctx: pages.Context, change: { [name: string]: string | number | undefined }): string {
  const all = Object.entries({ ...ctx.req.query(), ...change }).filter(([, v]) => v !== undefined && v !== '')
  return '?' + all.map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`).join('&')
}
