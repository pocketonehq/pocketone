// Asks before restoring the database to ?at=, then does. The app restarts to apply it.
import { refused } from 'api'
import { home, input, parse, restore, when } from './_private/history'

export default {
  load(ctx) {
    const at = parse(ctx.req.query('at'))
    ctx.meta('title', 'Restore')
    const page = { parents: [{ label: 'Point-in-time restore', href: home }] }
    if (at) return { ...page, at, when: when(at), back: `${home}?at=${input(at)}` }
    ctx.res.status(400)
    return { ...page, problem: 'Pick the date and time to restore to.', back: home }
  },
  post(ctx) {
    if (!ctx.data.at) return
    try {
      restore(ctx, ctx.data.at)
      return { restoring: true }
    } catch (e) {
      ctx.res.status(400)
      return refused(e)
    }
  },
} satisfies pages.Handlers
