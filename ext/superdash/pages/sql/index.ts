// Runs a query through PocketBase's own SQL API, which allows it 3 minutes and returns 1000 rows at most.
import { print, refused } from 'api'

// Words that may change something, wherever they are in the query, so a write inside a WITH is asked about too.
const writes = ['ALTER ', 'REPLACE ', 'INSERT ', 'CREATE ', 'UPDATE ', 'DELETE ', 'DROP ', 'DETACH ', 'PRAGMA ']
const mayWrite = (query: string) => {
  const s = query.replace(/[\s;]/g, ' ').toUpperCase() + ' '
  return writes.some((w) => s.includes(w))
}

export default {
  load: () => ({ query: '', asked: '', confirm: '', result: null, problem: '', more: [] }),
  post(ctx) {
    ctx.req.files('') // reads the form
    const sent = (name: string): string => ctx.req.event.request.postForm?.[name]?.[0] ?? ''
    const query = sent('query').replace(/\r\n?/g, '\n'), typed = { query, asked: sent('asked') }
    if (!query.trim() || sent('cancel')) return typed
    // an app that hides its collection controls asks about the first query too, whatever it is
    const ask = mayWrite(query) || (!typed.asked && ctx.app.settings().meta.hideControls)
    if (ask && sent('confirmed') !== print(query)) return { query, asked: '1', confirm: print(query) }
    try {
      return { ...typed, result: ctx.pb().sql.run(query.trim()) }
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { ...typed, problem, more: Object.values(errors) }
    }
  },
} satisfies pages.Handlers
