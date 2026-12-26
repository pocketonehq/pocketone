// Who a campaign goes to: a collection's records that match a filter, or the rows of a query.
import { count, refused } from 'api'
import { read, type Input } from 'inputs'
import { tab } from '../../_private/campaign'
import { op } from '../../_private/mail'

const collections = (ctx: pages.Context): any[] => (ctx.data.collections ??= ctx.pb().collections.getFullList({ sort: 'name' }).filter((c: any) => !c.name.startsWith('_')))

// The fields that can hold an address: email and text, and JSON in a view, which is what an expression comes out as.
// Email fields first.
function addresses(col: any): string[] {
  const fields = (col?.fields ?? []).filter((f: any) => !['id', 'tokenKey'].includes(f.name) && (['email', 'text'].includes(f.type) || (f.type === 'json' && col.type === 'view')))
  return [...fields.filter((f: any) => f.type === 'email'), ...fields.filter((f: any) => f.type !== 'email')].map((f: any) => f.name)
}
const named = (ctx: pages.Context, name: string) => collections(ctx).find((c) => c.name === name)

const values = ({ audience: a }: any) => ({ by: a?.sql ? 'sql' : 'filter', collection: a?.collection ?? '', filter: a?.filter ?? '', email_field: a?.email_field || 'email', sql: a?.sql ?? '' })
const fields = (ctx: pages.Context, c: any): Input[] => [
  { key: 'by', label: 'Choose people from', type: 'select', options: [{ value: 'filter', label: 'A collection and a filter' }, { value: 'sql', label: 'An SQL query' }] },
  { key: 'collection', label: 'Collection', type: 'select', options: [...(c.audience?.collection ? [] : [{ value: '', label: 'Choose a collection' }]), ...collections(ctx).map((c) => ({ value: c.name, label: c.type === 'view' ? `${c.name} (view)` : c.name }))],
    help: 'The message can use any of its fields, as {{record.field}}. A view can bring data together from several collections.' },
  { key: 'filter', label: 'Filter', type: 'text', placeholder: 'verified = true', help: 'Written like an API rule. Leave it empty to send to everyone.' },
  { key: 'email_field', label: 'Email field', type: 'select', options: addresses(named(ctx, values(c).collection)).map((value) => ({ value })) },
  { key: 'sql', label: 'Query', type: 'code', code: 'sql', placeholder: 'SELECT email, name FROM users', help: 'A read-only SELECT with an email column. The message can use the others, as {{record.column}}.' },
]

// The audience as chosen. Another collection has its own email field, and the old one's filter doesn't fit it.
function chosen(ctx: pages.Context, v: any, c: any) {
  if (v.by === 'sql') return { sql: v.sql }
  const was = values(c), can = addresses(named(ctx, v.collection))
  if (v.collection !== was.collection && v.filter === was.filter) v.filter = ''
  if (!can.includes(v.email_field)) v.email_field = can.includes('email') ? 'email' : can[0] ?? ''
  return { collection: v.collection, filter: v.filter, email_field: v.email_field }
}

export default tab('audience', {
  values,
  fields,
  load: (ctx) => ({ addresses: Object.fromEntries(collections(ctx).map((c) => [c.name, addresses(c)])) }),
  body(ctx, typed, errors, c) {
    if (typed.by === 'sql' && !typed.sql.trim()) errors.sql = 'Write the query.'
    if (typed.by === 'filter' && !typed.collection) errors.collection = 'Choose a collection.'
    return { audience: chosen(ctx, typed, c) }
  },
  other(ctx, action) {
    if (action !== 'count') return
    const { c } = ctx.data, { values: typed } = read(ctx, fields(ctx, c), values(c))
    try {
      const n = op(ctx, 'count', { audience: chosen(ctx, typed, c), transactional: c.transactional, topic: c.topic })
      const sample = n.sample.length ? `${n.count > n.sample.length ? ', such as ' : ': '}${n.sample.join(', ')}` : ''
      return { values: typed, result: { ok: true, message: `${count(n.count, 'recipient')}${sample}.${n.suppressed ? ` ${count(n.suppressed, 'address', 'addresses')} more ${n.suppressed === 1 ? 'matches, but is' : 'match, but are'} suppressed.` : ''}` } }
    } catch (e) {
      return { values: typed, result: { ok: false, message: refused(e).problem } }
    }
  },
})
