// Changes a superuser's email or password, or signs them out. Your own account stays signed in in this browser.
import { meanwhile } from 'api'
import { isMe, staySignedIn } from 'session'
import { accounts, form, parents, save, superuser } from './_private/superusers'

export default {
  load(ctx) {
    const who = superuser(ctx)
    ctx.meta('title', who.email)
    return { parents: parents(), who, me: isMe(ctx, { name: '_superusers' }, who.id), ...form(who.email, false) }
  },
  post(ctx) {
    const { who, me, was } = ctx.data
    const sent = ctx.req.event.request
    const signout = sent.postFormValue('action') === 'signout'
    if (!signout && sent.postFormValue('was') !== was) return save(ctx, () => { throw { status: 409, response: { message: meanwhile } } })
    const { saved, ...again } = save(ctx, ({ email, password, passwordConfirm }) => accounts(ctx).update(who.id,
      signout ? { 'tokenKey:autogenerate': '' } : { ...(email === who.email ? {} : { email }), ...(password || passwordConfirm ? { password, passwordConfirm } : {}) }))
    if (!saved) return again
    if (me) staySignedIn(ctx)
    return ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: !signout ? 'Saved.' : me ? 'Signed out everywhere else.' : 'Signed out everywhere.' })
  },
} satisfies pages.Handlers
