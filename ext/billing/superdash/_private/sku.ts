// The form for a SKU.
import { print } from 'api'
import { read, type Input } from 'inputs'
import { kinds } from './billing'

export const crumbs = [{ label: 'SKUs', href: '/_/billing/skus' }]

const fields = (saved: boolean): Input[] => [
  { key: 'name', label: 'Name', type: 'text', placeholder: 'Pro, monthly' },
  { key: 'key', label: 'SKU', type: 'text', required: true, placeholder: 'pro.month', help: 'What your code calls it.' + (saved ? ' Items and prices keep the old name when you change it here, so they stop matching this SKU.' : '') },
  { key: 'kind', label: 'Kind', type: 'select', options: [{ value: 'subscription', label: kinds.subscription + ': renews' }, { value: 'order', label: kinds.order }] },
  { key: 'grants', label: 'Grants', type: 'lines', placeholder: 'instances 1', help: 'What the buyer gets for each unit: a name and a whole number on each line.' },
  { key: 'active', label: 'On sale', type: 'bool', help: 'People who bought it earlier keep it either way.' },
  { key: 'description', label: 'Description', type: 'textarea' },
  { key: 'sort', label: 'Sort', type: 'number', help: 'Where it goes in the list: lower first.' },
]

const lines = (grants: any) => Object.entries(grants ?? {}).map(([name, n]) => `${name} ${JSON.stringify(n)}`)

/** What the form starts with. */
export function filled(rec?: any) {
  const values = rec
    ? { key: rec.key, name: rec.name, description: rec.description, kind: rec.kind, grants: lines(rec.grants), active: rec.active, sort: rec.sort }
    : { key: '', name: '', description: '', kind: 'subscription', grants: [], active: true, sort: 0 }
  return { fields: fields(!!rec), values, errors: {}, was: print(values) }
}

/** What was typed, and the same as a record's fields. */
export function typed(ctx: pages.Context) {
  const { values, errors } = read(ctx, ctx.data.fields, ctx.data.values)
  const grants: [string, number][] = []
  for (const line of values.grants) {
    const m = /^(.*\S)\s+(-?\d+)$/.exec(line)
    if (m) grants.push([m[1], Number(m[2])])
    else errors.grants = `"${line}" isn't a name and a whole number, such as instances 1.`
  }
  return { values, errors, record: { ...values, grants: Object.fromEntries(grants) } }
}
