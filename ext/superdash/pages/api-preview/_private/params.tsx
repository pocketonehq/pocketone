// What each parameter means. Every call that takes one uses the text here.
import code from './sample'
import { value, type Collection, type Field } from './example'

export type Param = { name: string; type: string; about: any; required?: boolean }

const p = (name: string, type: string, about: any, required?: boolean): Param => ({ name, type, about, required })
export const need = (name: string, about: any, type = 'String') => p(name, type, about, true)
export const may = (name: string, about: any, type = 'String') => p(name, type, about, false)

export const id = (does: string) => ({ kind: 'In the path', rows: [p('id', 'String', `The id of the record to ${does}.`)] })

const operators = [['=', 'equal'], ['!=', 'not equal'], ['>', 'greater than'], ['>=', 'greater than or equal'], ['<', 'less than'], ['<=', 'less than or equal'],
  ['~', 'contains'], ['!~', "doesn't contain"]]

const page = p('page', 'Number', 'Which page of the list to get. Default 1.')
const perPage = p('perPage', 'Number', 'How many records a page has. Default 30.')
const sort = (view: boolean) => p('sort', 'String', <>
  <p>The fields to sort by, separated by commas. A <code>-</code> before one sorts it in descending order.</p>
  {code({ text: '// newest first, then by id\n?sort=-created,id' })}
  <p>Besides the fields that aren't hidden, it takes <code>@random</code>{!view && <> and <code>@rowid</code></>}.</p>
</>)
const filter = p('filter', 'String', <>
  <p>Which records to get.</p>
  {code({ text: "?filter=(id='abc' && created>'2026-01-01')" })}
  <p>Query parameters have to be URL encoded. The SDKs do that.</p>
  <details><summary>What a filter can have</summary>
    <p>A filter is <code>OPERAND OPERATOR OPERAND</code>. An operand is a field, a function, text in single or double quotes, a number, <code>null</code>, <code>true</code> or <code>false</code>. The operators:</p>
    <ul>{operators.map(([op, means]) => <li><code>{op}</code> {means}</li>)}</ul>
    <p>For <code>~</code> and <code>!~</code>, the text on the right is wrapped in <code>%</code>, which matches anything, unless it has one already.</p>
    <p>With a <code>?</code> in front ({operators.map(([op], i) => <>{i ? ', ' : ''}<code>?{op}</code></>)}), it's enough that one of several values matches.</p>
    <p>Combine filters with <code>&&</code> (and), <code>||</code> (or) and <code>(...)</code>.</p>
    <p><a href="https://pocketone.dev/docs/api-rules#the-filter-language" target="_blank" rel="noopener">Filter docs</a></p>
  </details>
</>)
const expand = p('expand', 'String', <>
  <p>Relations whose records to include.</p>
  {code({ text: '?expand=relField1,relField2.subRelField' })}
  <p>Up to 6 levels deep. They're added to each record as <code>expand</code>, such as <code>{'"expand": {"relField1": {...}}'}</code>. Only records the caller may view are included.</p>
</>)
const fields = p('fields', 'String', <>
  <p>The fields to return, separated by commas. Default: all of them.</p>
  {code({ text: '// every field of the record, and one of an expanded relation\n?fields=*,expand.relField.someField' })}
  <p><code>*</code> stands for every field at its level.</p>
  <p><code>:excerpt(maxLength, withEllipsis?)</code> after a field returns the start of it as plain text, such as <code>?fields=*,someTextField:excerpt(200,true)</code>.</p>
</>)
const skipTotal = p('skipTotal', 'Boolean', <>
  <p>With <code>true</code>, records aren't counted, and <code>totalItems</code> and <code>totalPages</code> are -1. That makes a search faster when you don't need the totals.</p>
  <p>The SDKs' <code>getFirstListItem()</code> and <code>getFullList()</code> set it.</p>
</>)

const query = (...rows: Param[]) => ({ kind: 'In the query', rows })
export const ofList = (view: boolean) => query(page, perPage, sort(view), filter, expand, fields, skipTotal)
export const ofRecord = query(expand, fields)
export const ofFields = query(fields)
export const body = (...rows: (Param | string)[]) => ({ kind: 'In the body', rows })

function type(f: Field): string {
  if (f.type === 'file') return 'File'
  const v = value(f, true)
  if (Array.isArray(v)) return 'Array'
  return { string: 'String', number: 'Number', boolean: 'Boolean', object: 'Object' }[typeof v as string]!
}

/** The body of a create or an update: the collection's own fields. */
export function record(c: Collection, update: boolean) {
  const account = c.type === 'auth' ? ['email', 'emailVisibility', 'password', 'verified'] : []
  const required = (f: Field) => !update && f.required && !f.autogeneratePattern
  const others = c.fields
    .filter((f) => !f.hidden && f.type !== 'autodate' && !account.includes(f.name) && !(update && f.name === 'id'))
    .map((f) => p(f.name, type(f), <>A <code>{f.type}</code> field.{f.help && ' ' + f.help}</>, required(f)))
  if (!account.length) return body(...others)
  const needed = (name: string) => required(c.fields.find((f) => f.name === name)!)
  return body('The account',
    p('email', 'String', update ? "The account's email address. Only superusers and accounts with Manage access can change it here." : "The account's email address.", needed('email')),
    p('emailVisibility', 'Boolean', 'Whether other people see the email address in the record. Superusers and the account itself always do.', needed('emailVisibility')),
    ...(update ? [may('oldPassword', "The account's password now. Needed to change the password, except for superusers and accounts with Manage access.")] : []),
    p('password', 'String', update ? 'The new password.' : 'The password.', !update),
    p('passwordConfirm', 'String', 'The same password again.', !update),
    may('verified', 'Whether the email address is confirmed. Only superusers and accounts with Manage access can set it.', 'Boolean'),
    ...(others.length ? ['Other fields', ...others] : []))
}
