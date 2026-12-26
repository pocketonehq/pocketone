// The form for a record. A value has three shapes: the record's, the form's (raw: strings, as typed) and the one sent to
// PocketBase. Only what was changed is sent.
import { api, list, many, record, refusal, type Collection, type Field } from './records'

type Raw = any

const lines = (s: string) => s.replace(/\r\n?/g, '\n') // a browser sends every line break as \r\n

// JSON as stored, indented when that loses nothing: numbers too long for JavaScript stay as they are.
function indented(stored: string): string {
  try {
    const v = JSON.parse(stored)
    return v === null ? '' : JSON.stringify(v) === stored ? JSON.stringify(v, null, 2) : stored
  } catch {
    return stored
  }
}

/** A record's value as the form has it. stored is the record itself, for the JSON its API answer rounds. */
export function toRaw(f: Field, v: any, stored?: core.Record): Raw {
  switch (f.type) {
    case 'password': return ''
    case 'bool': return !!v
    case 'number': return v === undefined ? '' : String(v)
    case 'select':
    case 'relation': return list(v)
    case 'file': return { keep: list(v) }
    case 'json': return stored ? indented(stored.getString(f.name)) : ''
    case 'date': return v ? v.replace(' ', 'T').replace('Z', '') : ''
    case 'geoPoint': return { lon: String(v?.lon ?? 0), lat: String(v?.lat ?? 0) }
    default: return lines(v ?? '')
  }
}

// The form's names are field.<name>, so a field can't be mistaken for anything else sent with it.
function submitted(ctx: pages.Context, f: Field): Raw {
  const all = (name: string): string[] => [...(ctx.req.event.request.postForm[name] ?? [])]
  const name = 'field.' + f.name
  const one = all(name)[0] ?? ''
  switch (f.type) {
    case 'bool': return one === 'on'
    case 'select':
    case 'relation': return all(name).filter(Boolean)
    case 'file': return { keep: all(name + '.keep') }
    case 'geoPoint': return { lon: all(name + '.lon')[0] ?? '', lat: all(name + '.lat')[0] ?? '' }
    case 'date': return one && !isNaN(Date.parse(one + 'Z')) ? new Date(one + 'Z').toISOString().replace('Z', '') : one
    case 'number': return one.trim()
    default: return lines(one)
  }
}

/** Tells whether a value was changed: the form sends back the one it was shown with. */
export const print = (f: Field, raw: Raw): string =>
  $security.sha256(JSON.stringify(f.type === 'number' ? Number(raw || 0) || raw || 0 : raw)).slice(0, 16)

const number = (s: string) => {
  const n = Number(s || 0)
  if (!isFinite(n)) throw new Error('This must be a number.')
  return n
}

// put adds the field to what's sent.
function put(ctx: pages.Context, f: Field, raw: Raw, body: any, now: Raw) {
  switch (f.type) {
    case 'number': body[f.name] = number(raw); break
    case 'geoPoint': body[f.name] = { lon: number(raw.lon), lat: number(raw.lat) }; break
    case 'date': body[f.name] = raw && raw.replace('T', ' ') + 'Z'; break
    case 'json': {
      const s = raw.trim()
      try {
        if (s) JSON.parse(s)
      } catch (e: any) {
        throw new Error("This isn't valid JSON: " + e.message)
      }
      body[f.name] = s || null // as text, which PocketBase stores as it's written
      break
    }
    case 'select':
    case 'relation': body[f.name] = many(f) ? raw : (raw[0] ?? ''); break
    case 'file': {
      const added = [...ctx.req.files('field.' + f.name)]
      const shown: string[] = [...(ctx.req.event.request.postForm[`field.${f.name}.shown`] ?? [])]
      const gone = shown.filter((name) => !raw.keep.includes(name))
      const kept: string[] = raw.keep.filter((name: string) => now.keep.includes(name))
      if (added.length && !many(f)) body[f.name] = added // takes the old one's place
      else {
        if (kept.join('/') !== now.keep.filter((name: string) => kept.includes(name)).join('/')) {
          body[f.name] = [...kept, ...now.keep.filter((name: string) => !shown.includes(name))] // in another order, with the ones added meanwhile
        } else if (gone.length) body[f.name + '-'] = gone
        if (added.length) body[f.name + '+'] = added
      }
      break
    }
    default: body[f.name] = raw
  }
}

/** The fields a form has. PocketBase sets the automatic dates itself, and an id is chosen once. */
export const formFields = (c: Collection, adding: boolean) => c.fields.filter((f) => f.type !== 'autodate' && (adding || f.name !== 'id'))

function raws(c: Collection, rec: any, stored?: core.Record) {
  return Object.fromEntries(c.fields.map((f) => [f.name, toRaw(f, rec[f.name], stored)]))
}

/** What the form shows: the values, and the print of each. */
export function filled(c: Collection, rec: any, stored?: core.Record) {
  const raw = raws(c, rec, stored)
  return { raw, prints: Object.fromEntries(c.fields.map((f) => [f.name, print(f, raw[f.name])])) }
}

/** Whether changing the field of a saved record is asked about, with a box named sure. Superusers are always verified. */
export const byHand = (c: Collection, f: Field) => c.auth && f.name === 'verified' && c.name !== '_superusers'
export const sure = 'sure.verified'

const unsaved = "This wasn't saved. Check the fields below."

/** Saves the form: the saved record, or what was typed and what's wrong with it. */
export function save(ctx: pages.Context, c: Collection, id?: string): { saved?: any; raw?: any; prints?: any; problem?: string; errors?: any } {
  ctx.req.files('') // reads the form
  const postForm = ctx.req.event.request.postForm
  // a new record is compared with an empty one, whatever the form started with
  const now = id ? filled(c, record(ctx, c, id), ctx.app.findRecordById(c.name, id)) : filled(c, {})
  const typed: any = { [sure]: postForm[sure]?.[0] === 'on' }, prints: any = {}, errors: any = {}, body: any = {}
  for (const f of formFields(c, !id)) {
    const raw = (typed[f.name] = submitted(ctx, f))
    const shown = id ? (postForm[`field.${f.name}.print`]?.[0] ?? '') : now.prints[f.name]
    prints[f.name] = shown
    if (f.type !== 'file' && print(f, raw) === shown) continue
    if (f.type !== 'file' && shown !== now.prints[f.name] && print(f, raw) !== now.prints[f.name]) {
      errors[f.name] = 'Someone else changed this while you had it open. Save again to replace theirs with this.'
      prints[f.name] = now.prints[f.name]
    }
    try {
      put(ctx, f, raw, body, now.raw[f.name])
    } catch (e: any) {
      errors[f.name] = e.message
    }
    if (id && byHand(c, f) && raw !== now.raw[f.name] && !typed[sure]) errors[f.name] = 'Tick the box to change this by hand.'
    if (f.type === 'password') {
      typed[f.name] = '' // never sent back to the page
      if (c.auth && f.name === 'password') body.passwordConfirm = postForm.passwordConfirm?.[0] ?? ''
    }
  }
  // a page can't be sent back with these filled in
  const lost = [formFields(c, !id).some((f) => f.type === 'file' && ctx.req.files('field.' + f.name).length) && 'Pick the files again.',
    c.fields.some((f) => f.type === 'password' && body[f.name]) && 'Type the password again.'].filter(Boolean)
  const why = (problem: string) => [problem, ...lost].join(' ')
  if (Object.keys(errors).length) return { raw: typed, prints, errors, problem: why(unsaved) }
  try {
    const records = api(ctx, c)
    return { saved: id ? records.update(id, body) : records.create(body) }
  } catch (e) {
    const { message, fields } = refusal(e)
    if (fields.passwordConfirm) fields.password ??= fields.passwordConfirm
    for (const f of c.fields) if (f.type === 'file') fields[f.name] ??= fields[f.name + '+'] ?? fields[f.name + '-']
    const plain = /^Failed to (create|update) record\.$/.test(message) && Object.keys(fields).length // says less than the fields do
    return { raw: typed, prints, errors: fields, problem: why(plain ? unsaved : message) }
  }
}
