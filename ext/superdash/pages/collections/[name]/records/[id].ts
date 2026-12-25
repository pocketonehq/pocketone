// One record: change it, and for an account, the things an admin does for its owner.
import { api, collection, crumbs, href, label, record, recordHref, refusal } from '../../_private/records'
import { filled, save } from '../../_private/form'
import { locked } from 'superdash'
import { isMe, staySignedIn } from 'session'

export default {
  load(ctx) {
    const c = collection(ctx)
    const rec = record(ctx, c)
    ctx.meta('title', label(c, rec))
    const linked = c.auth ? ctx.pb().collection('_externalAuths').getFullList({ filter: ctx.pb().filter('collectionRef={:c} && recordRef={:id}', { c: c.id, id: rec.id }) }) : []
    return { parents: crumbs([c.name, href(c)]), c, rec, linked, locked: locked(ctx) && ctx.req.query('unlock') === undefined, errors: {}, ...(c.view ? {} : filled(c, rec, ctx.app.findRecordById(c.name, rec.id))) }
  },
  post(ctx) {
    const { c, rec } = ctx.data
    if (c.view) throw ctx.httpError(404)
    const done = (flash: string) => ctx.res.redirect(recordHref(c, rec.id), { status: 303, flash })
    const form = ctx.req.event.request
    const action = form.postFormValue('action')
    if (action) {
      if (!c.auth) throw ctx.httpError(400)
      try {
        switch (action) {
          case 'verify':
            api(ctx, c).requestVerification(rec.email)
            return done(`A verification email is on its way to ${rec.email}.`)
          case 'reset':
            api(ctx, c).requestPasswordReset(rec.email)
            return done(`A password reset email is on its way to ${rec.email}.`)
          case 'signout':
            api(ctx, c).update(rec.id, { 'tokenKey:autogenerate': '' })
            if (!isMe(ctx, c, rec.id)) return done('Signed out everywhere.')
            staySignedIn(ctx)
            return done('Signed out everywhere else.')
          default:
            throw ctx.httpError(400)
        }
      } catch (e: any) {
        if (e.__ppHttp) throw e
        ctx.res.status(400)
        return { problem: refusal(e).message }
      }
    }
    const { saved, ...again } = save(ctx, c, rec.id)
    if (saved) {
      if (isMe(ctx, c, rec.id)) staySignedIn(ctx)
      return done('Saved.')
    }
    ctx.res.status(400)
    return again
  },
} satisfies pages.Handlers
