// One of the emails PocketBase sends a collection's accounts, and a test of it.
import { print, refused } from 'api'
import type { Input } from 'inputs'
import { above, accounts, emails, save, values } from '../../../_private/signin'

export default {
  load(ctx) {
    const { c, coll } = accounts(ctx)
    const name = ctx.params.email
    if (!Object.hasOwn(emails, name)) throw ctx.httpError(404)
    const { label, path, placeholders } = emails[name]
    const fields: Input[] = [{ key: path + '.subject', label: 'Subject', type: 'text', required: true }, { key: path + '.body', label: 'Message (HTML)', type: 'code', code: 'html', required: true }]
    const now = values(coll, fields)
    ctx.meta('title', label)
    return { parents: above(c), c, coll, name, placeholders, fields, values: now, was: print(now), errors: {}, more: [], problem: '', to: ctx.auth!.email() }
  },
  post(ctx) {
    const { c, coll, name, fields, values: now } = ctx.data
    const form = ctx.req.event.request
    if (form.postFormValue('action') === 'test') {
      const to = form.postFormValue('to').trim()
      try {
        ctx.pb().settings.testEmail(c.id, to, name)
      } catch (e) {
        const { problem, errors } = refused(e)
        ctx.res.status(400)
        return { to, result: { ok: false, message: errors.email ? `${to || 'The address'}: ${errors.email}` : problem } }
      }
      return { to, result: { ok: true, message: `Sent to ${to}.` } }
    }
    const { saved, ...again } = save(ctx, fields, { now, coll: () => coll }, (change) => Object.keys(change).length ? ctx.pb().collections.update(c.id, change) : coll)
    return saved ? ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' }) : again
  },
} satisfies pages.Handlers
