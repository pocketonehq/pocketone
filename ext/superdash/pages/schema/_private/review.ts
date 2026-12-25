// What an import would do to the app's collections, worked out before it's sent to PocketBase's import API.
import { rules } from '../../collections/_private/schema'
import { strip } from './collections'

/** What was pasted isn't a list of collections. The message is for the page. */
export class Invalid extends Error {}

const unique = (list: any[]) => [...new Map(list.map((x) => [x.id || x, x])).values()] // the last of those with the same id
const isObject = (v: any) => v !== null && typeof v === 'object' && !Array.isArray(v)

/** The collections in the text, as PocketBase's own dashboard sends them. */
export function parse(text: string): any[] {
  let list: any
  try {
    list = JSON.parse(text.replace(/^\uFEFF/, '')) // some editors start a file with this mark
  } catch (e: any) {
    throw new Invalid(`This isn't valid JSON: ${e.message}`)
  }
  if (!Array.isArray(list) || !list.length) throw new Invalid('This has to be a list with at least one collection, as an export has it.')
  if (!list.every((c) => c?.id && c.name)) throw new Invalid('Every collection needs an id and a name.')
  if (!list.every((c) => !c.fields || (Array.isArray(c.fields) && c.fields.every((f: any) => f?.name)))) throw new Invalid('The fields of a collection have to be a list, each with a name.')
  return unique(list).map((c) => strip(c.fields ? { ...c, fields: unique(c.fields) } : c))
}

/** What to send. The import deletes what it isn't given, so the app's other collections go with it to be kept. */
export const merged = (old: any[], sent: any[]) => unique([...old, ...sent])

/** The app's collection with the same id or name. */
const match = (old: any[], c: any) => old.find((o) => o.id === c.id) ?? old.find((o) => o.name === c.name)

/** Whether something in the text has a name the app has too, under another id. */
export const otherIds = (old: any[], sent: any[]) => sent.some((c) => {
  const o = match(old, c)
  return o && (o.id !== c.id || (c.fields ?? []).some((f: any) => !o.fields.some((x: any) => x.id === f.id) && o.fields.some((x: any) => x.name === f.name)))
})

/** Gives the collections and fields in the text the ids the app has for them. */
export function useIds(old: any[], sent: any[]): any[] {
  for (const c of sent) {
    const o = match(old, c)
    if (!o) continue
    const was = c.id
    c.id = o.id
    for (const f of c.fields ?? []) f.id = o.fields.find((x: any) => x.name === f.name)?.id ?? f.id
    for (const f of sent.flatMap((x) => x.fields ?? [])) if (f.collectionId === was) f.collectionId = o.id
    // an index may be named after its collection's id
    c.indexes = c.indexes?.map((sql: string) => sql.replace(/create\s+(?:unique\s+)?\s*index\s*(?:if\s+not\s+exists\s+)?(\S*)\s+on/gi, (s) => s.replace(was, o.id)))
  }
  return sent
}

export type Row = { label: string; kind?: string; old?: string; now?: string }
export type Change = { kind: 'Added' | 'Changed' | 'Deleted'; id: string; name: string; was: string; rows: Row[] }

/** The text's value over the app's: what it leaves out stays as it is. */
const over = (old: any, now: any): any => now === undefined ? old : isObject(old) && isObject(now) ? { ...old, ...Object.fromEntries(Object.keys(now).map((k) => [k, over(old[k], now[k])])) } : now

const ordered = (v: any): any => Array.isArray(v) ? v.map(ordered) : isObject(v) ? Object.fromEntries(Object.keys(v).sort().map((k) => [k, ordered(v[k])])) : v
const same = (a: any, b: any) => JSON.stringify(ordered(a)) === JSON.stringify(ordered(b))
// a field isn't laid over the app's: an option it leaves out is empty
const empty = (v: any) => v === undefined || v === null || v === false || v === '' || (Array.isArray(v) && !v.length)
const sameOption = (a: any, b: any) => same(a, b) || ((a === undefined || b === undefined) && empty(a) && empty(b))

function shown(v: any, name = ''): string {
  const rule = rules.find((r) => r.name === name)
  if (rule && v === null) return rule.nobody || 'Superusers only'
  if (rule && v === '') return rule.anyone || 'Anyone'
  return v === undefined ? '' : typeof v === 'object' ? JSON.stringify(v, null, 2) : String(v)
}

/** Every difference between two collections, {} for one that isn't there, and the fields that go. */
function compare(old: any, now: any): { rows: Row[]; gone: any[] } {
  const rows: Row[] = [], deleted = !now.id
  for (const k of new Set([...Object.keys(old), ...Object.keys(now)])) {
    if (k === 'fields') continue
    const next = deleted ? undefined : over(old[k], now[k])
    if (!same(old[k], next)) rows.push({ label: k, old: shown(old[k], k), now: shown(next, k) })
  }
  const before: any[] = old.fields ?? []
  // PocketBase finds a system field by its name too, and never deletes one
  const pairs: { f: any; o: any }[] = (now.fields ?? []).map((f: any) => ({ f, o: before.find((o) => o.id === f.id) ?? before.find((o) => o.system && o.name === f.name && o.type === f.type) }))
  const gone = before.filter((o) => (deleted || !o.system) && !pairs.some((p) => p.o === o))
  for (const o of gone) rows.push({ label: `Field ${o.name}`, kind: 'Deleted', old: shown(o) })
  for (const { f, o } of pairs) {
    if (!o) continue
    for (const k of new Set([...Object.keys(o), ...Object.keys(f)])) {
      if (k !== 'id' && !sameOption(o[k], f[k])) rows.push({ label: `Field ${o.name}: ${k}`, old: shown(o[k]), now: shown(f[k]) })
    }
  }
  for (const { f, o } of pairs) if (!o) rows.push({ label: `Field ${f.name}`, kind: 'Added', now: shown(f) })
  return { rows, gone }
}

/** What changes, and which of the app's collections and fields go, with their data. */
export function review(old: any[], sent: any[]): { changes: Change[]; lost: { c: any; fields: any[] }[] } {
  const deleted: Change[] = [], changed: Change[] = [], lost: { c: any; fields: any[] }[] = []
  for (const o of old) {
    const now = sent.find((c) => c.id === o.id)
    if (!now) {
      if (o.system) continue // the import never deletes these
      deleted.push({ kind: 'Deleted', id: o.id, name: o.name, was: '', rows: compare(o, {}).rows })
      lost.push({ c: o, fields: [] })
      continue
    }
    const { rows, gone } = compare(o, now)
    if (rows.length) changed.push({ kind: 'Changed', id: o.id, name: now.name, was: now.name === o.name ? '' : o.name, rows })
    if (o.type !== 'view' && gone.length) lost.push({ c: o, fields: gone })
  }
  const added = sent.filter((c) => !old.some((o) => o.id === c.id)).map((c): Change => ({ kind: 'Added', id: c.id, name: c.name, was: '', rows: compare({}, c).rows }))
  return { changes: [...deleted, ...changed, ...added], lost }
}
