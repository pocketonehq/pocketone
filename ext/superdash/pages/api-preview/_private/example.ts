// Example records, bodies and answers, made from a collection's fields.
export type Field = { name: string; type: string; hidden: boolean; required: boolean; help: string; [option: string]: any }
export type Collection = { id: string; name: string; type: string; fields: Field[]; [option: string]: any }

const time = '2026-01-01 10:00:00.123Z'

// Code inside a JSON example: jsBody takes it out of its quotes.
const js = (code: string) => `⟦${code}⟧`
const newFile = (name: string) => js(`new File([...], '${name}')`)

/** An example value of a field, as PocketBase sends it, or as an app sends it. undefined: it isn't there. */
export function value(f: Field, sent = false): any {
  const many = f.maxSelect > 1
  switch (f.type) {
    case 'text': return f.primaryKey ? 'h6cd2wkrqa1y0ts' : 'example text'
    case 'editor': return 'Lorem ipsum dolor sit amet...'
    case 'number': return f.onlyInt ? 123 : 123.456
    case 'bool': return true
    case 'email': return 'test@example.com'
    case 'url': return 'https://example.com'
    case 'date': return time
    case 'autodate': return sent ? undefined : time
    case 'select': return many ? f.values.slice(0, 2) : f.values[0]
    case 'relation': return many ? ['RECORD_ID1', 'RECORD_ID2'] : 'RECORD_ID'
    case 'file': {
      const names = sent ? [newFile('test1.txt'), newFile('test2.txt')] : ['test1_52iwbgds7l.txt', 'test2_gbk3tkq9xz.txt']
      return many ? names : names[0]
    }
    case 'json': return { example: 123 }
    case 'geoPoint': return { lon: 0, lat: 0 }
    case 'password': return sent ? '123456789' : undefined
    default: return 'DATA' // a type an extension adds
  }
}

const values = (fields: Field[], sent = false) => Object.fromEntries(fields.filter((f) => !f.hidden).map((f) => [f.name, value(f, sent)]))
const json = (v: any) => JSON.stringify(v, null, 2)

export const record = (c: Collection) => ({ collectionId: c.id, collectionName: c.name, ...values(c.fields) })

function body(c: Collection, update: boolean, fields = c.fields) {
  const { id, ...out } = values(fields, true)
  if (c.type !== 'auth') return out
  delete out.verified
  if (update) delete out.email
  return { ...out, ...(update ? { oldPassword: '987654321' } : {}), password: '123456789', passwordConfirm: '123456789' }
}
export const jsBody = (c: Collection, update = false) => json(body(c, update)).replace(/"⟦(.*?)⟧"/g, '$1')
/** Without objects, and without files, which the Dart SDK takes apart from the body. */
export const dartBody = (c: Collection, update = false) => json(body(c, update, c.fields.filter((f) => !['file', 'json', 'geoPoint'].includes(f.type))))

export type Answer = { status: number; text: string }
export const answer = (status: number, v: any): Answer => ({ status, text: json(v) })
export const nothing: Answer = { status: 204, text: 'null' }
export const refusal = (status: number, message: string, data = {}) => answer(status, { status, message, data })
/** A refusal because of one field. */
export const invalid = (message: string, field: string, code = 'validation_required', why = 'Cannot be blank.') => refusal(400, message, { [field]: { code, message: why } })
export const superusersOnly = refusal(403, 'Only superusers can perform this action.')
export const notFound = refusal(404, "The requested resource wasn't found.")
