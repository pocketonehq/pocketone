// What the Schema and Rules pages share. A collection is changed through PocketBase's API, so its checks and the app's
// request hooks run, and a migration is written when the app writes them.
import { cut, meanwhile, print, refused } from 'api'
import { locked } from 'superdash'
import { href, type Collection } from './records'
export { meanwhile, print, refused }

export const tabs = (ctx: pages.Context, c: { name: string; auth: boolean }, current: string) =>
  [['Data', href(c)], ...(locked(ctx) && ['Data', 'API'].includes(current) ? [] : [['Schema', href(c, 'schema')], ['Rules', href(c, 'rules')], ...(c.auth ? [['Sign-in', href(c, 'sign-in')]] : [])]), ['API', `/_/api-preview/${c.name}/list`]].map(([label, href]) => ({ label, href, current: label === current ? 'page' : undefined }))

/** The collection with everything in it, as PocketBase's API has it. */
export const full = (ctx: pages.Context, c: { id: string }): any => ctx.pb().collections.getOne(c.id)

export const rules: { name: string; label: string; help: string; auth?: true; anyone?: string; nobody?: string }[] = [
  { name: 'listRule', label: 'List and search', help: "Decides which records someone gets when they ask the API for several at once, such as a page of results or a search. Records that don't match the rule are left out of the results, without an error." },
  { name: 'viewRule', label: 'View', help: 'Decides who can get a single record by its id.' },
  { name: 'createRule', label: 'Create', help: "Decides who can add a record. In this rule, a field's name stands for the value being added." },
  { name: 'updateRule', label: 'Update', help: "Decides who can change a record. In this rule, a field's name stands for the value already saved, and @request.body has the new one." },
  { name: 'deleteRule', label: 'Delete', help: 'Decides who can delete a record.' },
  { name: 'authRule', label: 'Sign in', help: 'Decides which accounts can sign in. With verified = true, only accounts with a confirmed email address can.', auth: true, anyone: 'Any account', nobody: 'Nobody' },
  { name: 'manageRule', label: 'Manage', help: "Decides who can change someone else's account the way a superuser can, such as giving it a new email address, or a new password without the old one. The Create and Update rules have to allow it too.", auth: true, anyone: '' },
]
export const rulesOf = (c: { type: string }) => rules.filter((r) => (c.type === 'view' ? ['listRule', 'viewRule'].includes(r.name) : !r.auth || c.type === 'auth'))

/** The errors no input of the page shows, as sentences. */
export function others(coll: any, errors: { [path: string]: string }): string[] {
  return Object.entries(errors).map(([path, message]) => {
    const [top, at, index] = path.split('.')
    if (top === 'oauth2' && at === 'providers' && coll.oauth2.providers[index]) return `Provider ${coll.oauth2.providers[index].name}: ${message}`
    const rule = rules.find((r) => r.name === top)
    const about = rule ? `${rule.label} rule` : top === 'fields' && coll.fields[at] ? `Field ${coll.fields[at].name}` : top === 'indexes' && coll.indexes[at] ? `Index ${indexName(coll.indexes[at])}` : top
    return `${about}: ${message}`
  })
}

// Indexes are kept as SQL.
export const indexName = (sql: string) => (/INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?(.+?)\s+ON\s/is.exec(sql)?.[1] ?? '').split('.').pop()!.replace(/[`"'[\]]/g, '')
export const indexUnique = (sql: string) => /^\s*CREATE\s+UNIQUE\s/i.test(sql)
/** What an index is on: its columns, and its WHERE. */
export const indexOn = (sql: string) => cut((/\sON\s+[^(]+(\(.*)$/is.exec(sql)?.[1] ?? sql).replace(/\s+/g, ' ').replace(/`/g, ''))
export const newIndex = (table: string, unique: boolean, columns: string[]) =>
  `CREATE ${unique ? 'UNIQUE ' : ''}INDEX \`idx_${$security.randomString(10)}\` ON \`${table}\` (${columns.map((c) => `\`${c}\``).join(', ')})`

/** The index with a column renamed: the same text when it doesn't use the column. */
export function indexRenamed(sql: string, from: string, to: string): string {
  const at = sql.indexOf('(')
  return sql.slice(0, at) + sql.slice(at).replace(/'(?:''|[^'])*'|`[^`]+`|"[^"]+"|\[[^\]]+\]|\w+/g, (word) =>
    word[0] !== "'" && word.replace(/[`"[\]]/g, '').toLowerCase() === from.toLowerCase() ? '`' + to + '`' : word)
}

/** A rule of collection name with one of its own fields renamed. */
export function ruleRenamed(rule: string, name: string, from: string, to: string): string {
  const own = new RegExp(`^(@request\\.body\\.|@collection\\.${name}(?::\\w+)?\\.)?${from}(?=[.:]|$)`)
  const back = new RegExp(`\\b${name}_via_${from}\\b`, 'g')
  return rule.replace(/'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|\/\/.*|[@\w.:]+/g, (word) =>
    /^['"/]/.test(word) ? word : word.replace(own, (_, before = '') => before + to).replace(back, `${name}_via_${to}`))
}

/** What else changes in the collection when a field is renamed. PocketBase refuses the rename without it. */
export function renaming(coll: any, from: string, to: string): any {
  const change: any = { indexes: coll.indexes.map((sql: string) => indexRenamed(sql, from, to)) }
  for (const { name } of rulesOf(coll)) if (coll[name]) change[name] = ruleRenamed(coll[name], coll.name, from, to)
  if (coll.type === 'auth') {
    const swap = (n: string) => (n === from ? to : n)
    change.passwordAuth = { ...coll.passwordAuth, identityFields: coll.passwordAuth.identityFields.map(swap) }
    const mapped = Object.entries<string>(coll.oauth2.mappedFields)
    if (mapped.some(([, v]) => v === from)) change.oauth2 = { mappedFields: Object.fromEntries(mapped.map(([k, v]) => [k, swap(v)])) }
    if (coll.mfa.rule) change.mfa = { ...coll.mfa, rule: ruleRenamed(coll.mfa.rule, coll.name, from, to) }
  }
  return change
}

/** The views whose query has a word in it. */
export const views = (ctx: pages.Context, word: string, all: any[] = ctx.pb().collections.getFullList()): string[] =>
  all.filter((c: any) => c.type === 'view' && new RegExp(`\\b${word}\\b`, 'i').test(c.viewQuery)).map((c: any) => c.name)

/** The rules and view queries, in any collection, that have a word in them once collection id has the change. */
export function mentions(ctx: pages.Context, word: string, id: string, change: any): string[] {
  const all: any[] = ctx.pb().collections.getFullList().map((c: any) => (c.id === id ? { ...c, ...change, name: c.name } : c))
  const has = new RegExp(`\\b(\\w+_via_)?${word}\\b`)
  const rules = all.flatMap((c: any) => rulesOf(c).filter((r) => c[r.name] && has.test(c[r.name])).map((r) => `${c.name} (${r.label} rule)`))
  return [...rules, ...views(ctx, word, all).map((name) => `${name} (query)`)]
}

/** What to ask before a rename that is saved with change: rename.ets shows it, and its button sends confirm. */
export const asking = (ctx: pages.Context, c: { id: string }, what: string, from: string, to: string, change: any) =>
  ({ what, from, to, left: mentions(ctx, from, c.id, change), confirm: print([from, to]) })

/** Runs a view's query without saving it: a few of its records, or what's wrong with it. */
export function tryQuery(ctx: pages.Context, query: string): { sample?: any[]; problem?: string } {
  try {
    return { sample: ctx.pb().collections.dryRunViewQuery(query).sample.map(({ collectionId, collectionName, ...r }: any) => r) }
  } catch (e) {
    const { problem, errors } = refused(e)
    return { problem: [problem, ...Object.values(errors)].join('\n') }
  }
}

/** How many records a collection has. */
export const count = (ctx: pages.Context, c: { name: string }): number => ctx.pb().collection(c.name).getList(1, 1).totalItems
export const records = (n: number) => (n === 1 ? '1 record' : `${String(n).replace(/\B(?=(\d{3})+$)/g, ',')} records`)

/** A page about a collection that only exists for one that keeps its own records. */
export const notView = (ctx: pages.Context, c: Collection) => {
  if (c.view) throw ctx.httpError(404)
  return c
}
