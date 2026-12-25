// Adds a superuser.
import { accounts, form, parents, save } from './_private/superusers'

export default {
  load(ctx) {
    ctx.meta('title', 'New superuser')
    return { parents: parents(), ...form('', true) }
  },
  post(ctx) {
    const { saved, ...again } = save(ctx, ({ email, password, passwordConfirm }) => accounts(ctx).create({ email, password, passwordConfirm }))
    return saved ? ctx.res.redirect('/_/superusers', { status: 303, flash: `Added ${saved.email}.` }) : again
  },
} satisfies pages.Handlers
