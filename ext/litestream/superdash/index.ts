// How far back the database can be restored, the form to do it, and where the history is kept (its settings/v1 section).
import settings from 'settings'
import { input, parse, status, when } from './_private/history'

const { load, post } = settings('litestream')
const places: { [destination: string]: string } = { s3: 'in your S3 bucket', storage: "in the server's storage", local: "on the server's disk" }

function history(ctx: pages.Context) {
  let st
  try {
    st = status(ctx)
  } catch (e: any) {
    // such as a bucket that can't be opened: the settings below are where to fix it
    return { failed: e.response?.message || e.message }
  }
  const { last, restoring } = st
  if (!st.window) return { restoring }
  const earliest = new Date(Date.parse(st.window.earliest) + 1000) // the input has whole seconds
  const before = last && new Date(Math.ceil(Date.parse(last.done) / 1000) * 1000 - 1000)
  return {
    restoring,
    from: when(st.window.earliest), to: when(st.window.latest), place: places[st.destination],
    min: input(earliest), max: input(new Date()),
    at: input(parse(ctx.req.query('at')) ?? new Date(Math.max(+earliest, Date.now() - 5 * 60 * 1000))),
    last: last && { at: when(last.at), done: when(last.done), error: last.error, recent: Date.now() - Date.parse(last.done) < 60 * 60 * 1000, before: before! >= earliest ? input(before!) : '' },
  }
}

export default {
  load: (ctx) => ({ ...(load!(ctx) as any), history: history(ctx) }),
  post,
} satisfies pages.Handlers
