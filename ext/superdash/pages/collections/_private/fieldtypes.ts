// The types of field and their options, and the form for one field.
import { list } from './records'

type Kind = 'whole' | 'number' | 'bool' | 'lines' | 'text' | 'date' | 'collection'
type Option = { name: string; label: string; kind: Kind; help?: string; start?: any; main?: true; usual?: { [label: string]: string }; more?: More }
// main: one most fields set, so it isn't under More options
type More = { title: string; text: string; rows: [code: string, means: string][]; end?: string } // opened under the option

const pattern: Option = { name: 'pattern', label: 'Pattern', kind: 'text', help: 'A regular expression the value must match, such as ^[a-z0-9]+$' }
const domains: Option[] = [
  { name: 'onlyDomains', label: 'Only these domains', kind: 'lines', help: 'One on each line. Fill in this or the next one, not both.' },
  { name: 'exceptDomains', label: 'Any domain except', kind: 'lines' },
]
const maxSelect = (what: string): Option => ({ name: 'maxSelect', label: `How many ${what} a record can have`, kind: 'whole', start: 1, main: true,
  help: 'Going from more than one to one keeps only the last one each record has.' })

// The types of file most fields take.
const office = 'application/vnd.openxmlformats-officedocument.'
const files = {
  Images: 'image/jpeg image/png image/svg+xml image/gif image/webp',
  Documents: `application/pdf application/msword ${office}wordprocessingml.document application/vnd.ms-excel ${office}spreadsheetml.sheet`,
  Videos: 'video/mp4 video/mpeg video/x-msvideo video/quicktime video/3gpp',
  Archives: 'application/zip application/x-7z-compressed application/x-rar-compressed',
}

const thumbs: More = { title: 'Formats', text: 'A size in pixels, with a letter at the end for some:', rows: [
  ['100x50', 'fills 100 by 50, cut to fit around the center'],
  ['100x50t', 'the same, keeping the top'],
  ['100x50b', 'the same, keeping the bottom'],
  ['100x50f', 'the whole picture, made small enough to fit in 100 by 50'],
  ['0x50', '50 high, and as wide as that makes it'],
  ['100x0', '100 wide, and as high as that makes it'],
], end: 'A thumbnail is made the first time one is asked for, with ?thumb=100x50 after the address of the file.' }

// JSONField.PrepareValue in core/field_json.go
const conversion: More = { title: 'How text is converted', text: "A form can only send text, so text sent for this field is read as JSON when it looks like it. That's also done in a JSON request:", rows: [
  ['true, false, null', 'become those values'],
  ['12.5', 'becomes a number'],
  ['[1,2,3]', 'becomes a list'],
  ['{"a":1}', 'becomes an object'],
  ['"12.5"', 'text in double quotes becomes the text inside them'],
], end: 'Any other text is kept as text, and so is empty text and anything above that isn\'t valid JSON. To keep text such as 12.5 or true as it is, send it in double quotes, or inside an object: {"data": "12.5"}.' }

export const types: { [type: string]: { label: string; icon: string; required?: string; options: Option[] } } = {
  text: { label: 'Plain text', icon: 'type', options: [
    { name: 'min', label: 'Shortest length', kind: 'whole' }, { name: 'max', label: 'Longest length', kind: 'whole', help: '5,000 when empty.' }, pattern,
    { name: 'autogeneratePattern', label: 'Make one up from', kind: 'text', help: 'A pattern a new record without a value gets one from, such as [a-z0-9]{8}' }] },
  editor: { label: 'Rich text', icon: 'file-text', options: [{ name: 'maxSize', label: 'Largest size in bytes', kind: 'whole', help: '5 MB when empty.' },
    { name: 'convertURLs', label: "Keep the app's own address out of links and pictures", kind: 'bool' }] },
  number: { label: 'Number', icon: 'hash', required: "Can't be empty or 0", options: [{ name: 'min', label: 'Smallest', kind: 'number' }, { name: 'max', label: 'Largest', kind: 'number' }, { name: 'onlyInt', label: 'Whole numbers only', kind: 'bool', main: true }] },
  bool: { label: 'Yes or no', icon: 'toggle-left', required: 'Must be true', options: [] },
  email: { label: 'Email', icon: 'mail', options: domains },
  url: { label: 'URL', icon: 'link', options: domains },
  date: { label: 'Date', icon: 'calendar', options: [{ name: 'min', label: 'Earliest (UTC)', kind: 'date' }, { name: 'max', label: 'Latest (UTC)', kind: 'date' }] },
  autodate: { label: 'Automatic date', icon: 'calendar-clock', options: [{ name: 'onCreate', label: 'Set when a record is added', kind: 'bool', start: true, main: true }, { name: 'onUpdate', label: 'Set when a record is changed', kind: 'bool', main: true }] },
  select: { label: 'Choice', icon: 'list', options: [{ name: 'values', label: 'Choices', kind: 'lines', help: 'One on each line.', main: true }, maxSelect('choices')] },
  file: { label: 'File', icon: 'paperclip', options: [maxSelect('files'), { name: 'maxSize', label: 'Largest file in bytes', kind: 'whole', help: '5 MB when empty.' },
    { name: 'mimeTypes', label: 'Types of file', kind: 'lines', help: 'One on each line, such as image/png. Any type when empty.', usual: files, main: true },
    { name: 'thumbs', label: 'Sizes of thumbnail', kind: 'lines', help: 'One on each line, such as 480x720. 100x100 is always there.', more: thumbs },
    { name: 'protected', label: 'Protected: opening a file needs a token and the View rule', kind: 'bool' }] },
  relation: { label: 'Relation', icon: 'share-2', options: [{ name: 'collectionId', label: 'To records of', kind: 'collection', main: true }, { name: 'minSelect', label: 'Fewest it can have', kind: 'whole' }, maxSelect('of them'),
    { name: 'cascadeDelete', label: 'Delete this record when the one it points to is deleted', kind: 'bool', main: true }] },
  json: { label: 'JSON', icon: 'braces', options: [{ name: 'maxSize', label: 'Largest size in bytes', kind: 'whole', help: '1 MB when empty.', more: conversion }] },
  geoPoint: { label: 'Place on a map', icon: 'map-pin', options: [] },
  password: { label: 'Password', icon: 'key-round', options: [{ name: 'min', label: 'Shortest length', kind: 'whole' }, { name: 'max', label: 'Longest length', kind: 'whole', help: '71 at most.' }, pattern,
    { name: 'cost', label: 'Bcrypt cost', kind: 'whole', help: '10 when empty.' }] },
}
export const typeLabel = (type: string) => types[type]?.label ?? type
export const typeIcon = (type: string) => types[type]?.icon ?? 'puzzle' // a type an extension adds

// The options of every type, and the ones this field's type has.
const common = (f: any): Option[] => [
  ...(f.type === 'autodate' || f.primaryKey ? [] : [{ name: 'required', label: types[f.type]?.required ?? "Can't be empty", kind: 'bool' as Kind, main: true as const }]),
  ...(f.type === 'password' || f.primaryKey ? [] : [{ name: 'hidden', label: 'Hidden: only superusers see it', kind: 'bool' as Kind, main: true as const }]),
  ...(f.type === 'password' ? [] : [{ name: 'presentable', label: 'A record goes by this field where another one points to it', kind: 'bool' as Kind }]),
  ...(f.type === 'autodate' ? [] : [{ name: 'help', label: 'Help shown under the input', kind: 'text' as Kind }]),
]
export const options = (f: any): Option[] => [...(types[f.type]?.options ?? []), ...common(f)]

/** A field to start from. */
export const blank = (type: string): any => ({ type, name: '', ...(type === 'password' ? { hidden: true } : {}), ...Object.fromEntries(types[type].options.filter((o) => o.start !== undefined).map((o) => [o.name, o.start])) })

/** An option as its input has it. */
export function shown(o: Option, f: any): any {
  const v = f[o.name]
  switch (o.kind) {
    case 'bool': return !!v
    case 'lines': return list(v).join('\n')
    case 'date': return v ? v.replace(' ', 'T').replace('Z', '') : ''
    case 'whole': return v ? String(v) : ''
    default: return v ?? ''
  }
}

/** The field with what was typed: problems by option. */
export function typed(ctx: pages.Context, f: any): { field: any; raw: any; errors: { [option: string]: string } } {
  const body = ctx.req.body(), field = { ...f }, raw: any = {}, errors: any = {}
  if (!f.system) field.name = (body.name ?? '').trim()
  for (const o of options(f)) {
    const s = String(body['option.' + o.name] ?? '').replace(/\r\n?/g, '\n')
    raw[o.name] = o.kind === 'bool' ? s === 'on' : s
    if (o.kind === 'collection' && f.id) continue // set once
    switch (o.kind) {
      case 'bool': field[o.name] = s === 'on'; break
      case 'lines': field[o.name] = s.split('\n').map((x) => x.trim()).filter(Boolean); break
      case 'date': field[o.name] = s && !isNaN(Date.parse(s + 'Z')) ? new Date(s + 'Z').toISOString().replace('T', ' ') : ''; break
      case 'whole':
      case 'number': {
        const n = Number(s)
        if (!isFinite(n) || (o.kind === 'whole' && !Number.isInteger(n))) errors[o.name] = o.kind === 'whole' ? 'This must be a whole number.' : 'This must be a number.'
        field[o.name] = s.trim() === '' && o.kind === 'number' ? null : n
        break
      }
      default: field[o.name] = o.kind === 'text' && o.name !== 'help' ? s.trim() : s
    }
  }
  return { field, raw, errors }
}

/** What a field's options say, in a few words for the table. */
export function summary(f: any, name: (id: string) => string): string {
  const out: string[] = []
  if (f.type === 'relation') out.push((f.maxSelect > 1 ? `up to ${f.maxSelect} of ` : 'to ') + name(f.collectionId))
  if (f.type === 'select') out.push((f.maxSelect > 1 ? `up to ${f.maxSelect} of ` : '') + f.values.join(', '))
  if (f.type === 'file') out.push(f.maxSelect > 1 ? `up to ${f.maxSelect} files` : 'one file')
  if (f.type === 'autodate') out.push([f.onCreate && 'when added', f.onUpdate && 'when changed'].filter(Boolean).join(' and '))
  const flags = ['required', 'hidden', 'presentable', 'protected'].filter((flag) => f[flag]).join(', ')
  return [...out, flags].filter(Boolean).join(' · ')
}
