// The form for a superuser, new or saved.
import { print, refused } from 'api'
import { read, type Input } from 'inputs'

export const accounts = (ctx: pages.Context) => ctx.pb().collection('_superusers')

/** One superuser, or a 404. */
export function superuser(ctx: pages.Context) {
  try {
    return accounts(ctx).getOne(ctx.params.id)
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}

export const parents = (...more: { label: string; href: string }[]) => [{ label: 'Superusers', href: '/_/superusers' }, ...more]

export function form(email: string, isNew: boolean) {
  const fields: Input[] = [
    { key: 'email', label: 'Email', type: 'email', required: true },
    { key: 'password', label: isNew ? 'Password' : 'New password', type: 'secret', required: isNew, placeholder: isNew ? ' ' : 'Leave empty to keep the one it has' },
    { key: 'passwordConfirm', label: 'Password again', type: 'secret', required: isNew, placeholder: ' ' },
  ]
  return { fields, values: { email, password: '', passwordConfirm: '' }, was: print(email), errors: {}, problem: '', more: [] }
}

/** Reads the form and sends it: what send returned, or what to show again. */
export function save(ctx: pages.Context, send: (typed: any) => any): { saved?: any; [data: string]: any } {
  const { values } = read(ctx, ctx.data.fields, ctx.data.values)
  try {
    return { saved: send(values) }
  } catch (e) {
    ctx.res.status(400)
    return { ...refused(e), values: { ...values, password: '', passwordConfirm: '' } } // passwords are never sent back to the page
  }
}
