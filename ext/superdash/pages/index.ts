// The home page: what needs attention, then the cards of the folders (home in their +superdash.ts).
import { dashboard, home } from './_private/superdash'

export const load = (ctx: pages.Context) => {
  const all = home(ctx), cards = all.filter((c) => !c.todo)
  // an account whose folders have no cards gets the sidebar's items as cards
  const items = cards.length ? [] : dashboard(ctx).sidebar.flatMap((s) => s.items)
  return { todo: all.filter((c) => c.todo), cards, items }
}
