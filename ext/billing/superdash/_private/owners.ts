// The accounts that have items, and the ones that could.
import { settings } from './billing'

/** Emails by account id, for items without one of their own: a manual grant has none. */
export function named(ctx: pages.Context, rows: any[]): { [owner: string]: string } {
  const pb = ctx.pb(), names: { [owner: string]: string } = {}
  const missing = rows.filter((it) => !it.email)
  for (const collection of new Set<string>(missing.map((it) => it.owner_collection))) {
    const ids = [...new Set<string>(missing.filter((it) => it.owner_collection === collection).map((it) => it.owner))]
    try {
      // a filter has a longest length, so a few at a time
      for (let i = 0; i < ids.length; i += 30) {
        const filter = ids.slice(i, i + 30).map((id) => pb.filter('id={:id}', { id })).join('||')
        for (const a of pb.collection(collection).getFullList({ filter })) names[a.id] = a.email
      }
    } catch (e: any) {
      if (e.status !== 404) throw e // the collection was deleted, and its items are still here
    }
  }
  return names
}

/** The collection whose records buy, or undefined in an app without ext/settings. */
export const buyers = (ctx: pages.Context): string | undefined => settings(ctx)?.ownerCollection
