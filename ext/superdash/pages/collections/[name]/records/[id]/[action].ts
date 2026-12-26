// Asks before emailing an account or signing it out everywhere, then does it.
import { api, cameFrom, collection, crumbs, label, record, recordHref, refusal, withBack } from '../../../_private/records'
import { isMe, staySignedIn } from 'session'

const actions: { [name: string]: { title: string; can: (rec: any) => boolean } } = {
  verify: { title: 'Send verification email', can: (rec) => !!rec.email && !rec.verified },
  reset: { title: 'Send password reset email', can: (rec) => !!rec.email },
  signout: { title: 'Sign out everywhere', can: () => true },
}

export default {
  load(ctx) {
    const c = collection(ctx), action = ctx.params.action
    if (!c.auth || !Object.hasOwn(actions, action)) throw ctx.httpError(404)
    const rec = record(ctx, c), { title, can } = actions[action]
    if (!can(rec)) throw ctx.httpError(404)
    const name = label(c, rec), back = cameFrom(ctx, c), about = withBack(recordHref(c, rec.id), c, back)
    ctx.meta('title', title)
    return { parents: crumbs([c.name, back], [name, about]), c, rec, name, about, action, me: isMe(ctx, c, rec.id), problem: '' }
  },
  post(ctx) {
    const { c, rec, about, action, me } = ctx.data
    const again = (problem: string) => (ctx.res.status(400), { problem })
    const done = (flash: string) => ctx.res.redirect(about, { status: 303, flash })
    if (action !== 'signout' && ctx.req.body().email !== rec.email) return again("The account's email address changed while you had this open. Nothing was sent.")
    try {
      if (action === 'verify') api(ctx, c).requestVerification(rec.email)
      else if (action === 'reset') api(ctx, c).requestPasswordReset(rec.email)
      else api(ctx, c).update(rec.id, { 'tokenKey:autogenerate': '' })
    } catch (e) {
      return again(refusal(e).message)
    }
    if (action !== 'signout') return done(`A ${action === 'verify' ? 'verification' : 'password reset'} email is on its way to ${rec.email}.`)
    if (me) staySignedIn(ctx)
    return done(me ? 'Signed out everywhere else.' : 'Signed out everywhere.')
  },
} satisfies pages.Handlers
