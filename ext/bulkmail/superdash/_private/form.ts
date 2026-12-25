// Saves a form over a record.
import { read, type Input } from 'inputs'
import { meanwhile, print, refused } from 'api'

export type Form = {
  collection: string
  record: any
  values: (record: any) => any // the record as the form has it
  fields: (ctx: pages.Context, record: any) => Input[]
  /** What to save. It adds to errors what PocketBase's own checks don't cover. */
  body: (ctx: pages.Context, typed: any, errors: any, record: any) => any
}

export function shown(ctx: pages.Context, f: Form) {
  const values = f.values(f.record)
  return { values, fields: f.fields(ctx, f.record), was: print(values), errors: {} }
}

/** Undefined when it's saved, or what to show again. */
export function save(ctx: pages.Context, f: Form): any {
  const now = f.values(f.record)
  const { values, errors } = read(ctx, f.fields(ctx, f.record), now)
  const again = (more: any) => (ctx.res.status(400), { values, errors, fields: f.fields(ctx, f.record), ...more })
  if (ctx.req.event.request.postFormValue('was') !== print(now)) return again({ problem: meanwhile })
  const body = f.body(ctx, values, errors, f.record)
  if (Object.keys(errors).length) return again({ problem: "This wasn't saved. Check the fields below." })
  try {
    ctx.pb().collection(f.collection).update(f.record.id, body)
  } catch (e) {
    const { problem, errors: why } = refused(e)
    const mine = (k: string) => k in values
    return again({ problem, errors: Object.fromEntries(Object.entries(why).filter(([k]) => mine(k))), more: Object.entries(why).filter(([k]) => !mine(k)).map(([k, m]) => `${k}: ${m}`) })
  }
}
