// Every item, latest change first, by status or by what's searched for, with the accounts that match.
import { ITEMS, statuses, words } from './_private/billing'
import { buyers, named } from './_private/owners'

export const load = (ctx: pages.Context) => {
  const pb = ctx.pb()
  const query = ctx.req.query()
  const q = (query.q ?? '').trim()
  const status = statuses.includes(query.status) ? query.status : ''
  // A manual grant has no email of its own, and someone to give one to may have nothing yet.
  const collection = buyers(ctx)
  const accounts = q && collection ? pb.collection(collection).getList(1, 20, { filter: pb.filter('email~{:q} || id={:q}', { q }), skipTotal: true }).items : []
  const theirs = accounts.map((a: any) => pb.filter('owner={:id}', { id: a.id }))
  const bought = new Set(theirs.length ? pb.collection(ITEMS).getFullList({ filter: theirs.join(' || '), fields: 'owner' }).map((it: any) => it.owner) : [])
  const filter = [
    q && '(' + [pb.filter('email~{:q} || owner={:q} || external_id={:q} || customer={:q} || sku={:q}', { q }), ...theirs].join(' || ') + ')',
    status && `status='${status}'`,
  ].filter(Boolean).join(' && ')
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)
  const found = pb.collection(ITEMS).getList(page, 100, { sort: '-updated', filter })
  return {
    q, status, options: statuses.map((s) => ({ value: s, label: words(s) })), rows: found.items, names: named(ctx, found.items), page, last: found.totalPages,
    accounts: status || page > 1 ? [] : accounts.filter((a: any) => !bought.has(a.id)),
    canGrant: !!collection,
  }
}
