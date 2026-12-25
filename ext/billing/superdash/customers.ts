// Every item, latest change first, by status or by what's searched for, with the accounts that match.
import { ITEMS, settings, statuses, words } from './_private/billing'

export const load = (ctx: pages.Context) => {
  const pb = ctx.pb()
  const query = ctx.req.query()
  const q = (query.q ?? '').trim()
  const status = statuses.includes(query.status) ? query.status : ''
  const filter = [
    q && pb.filter('(email~{:q} || owner={:q} || external_id={:q} || customer={:q})', { q }),
    status && `status='${status}'`,
  ].filter(Boolean).join(' && ')
  const page = Math.max(1, Math.floor(Number(query.page)) || 1)
  const found = pb.collection(ITEMS).getList(page, 100, { sort: '-updated', filter })

  // A manual grant has no email of its own, and someone to give one to may have nothing yet.
  const collection = q && !status ? settings(ctx)?.ownerCollection : ''
  const accounts = collection ? pb.collection(collection).getList(1, 20, { filter: pb.filter('email~{:q} || id={:q}', { q }), skipTotal: true }).items : []
  return { q, status, options: statuses.map((s) => [s, words(s)]), rows: found.items, page, last: found.totalPages, total: found.totalItems, accounts }
}
