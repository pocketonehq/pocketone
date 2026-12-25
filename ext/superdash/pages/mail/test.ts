// Sends one of a collection's email templates to an address. A link here can choose them: ?collection=users&template=otp
import { refused } from 'api'
import { read, type Input } from 'inputs'

const templates = [
  { value: 'verification', label: 'Verification' },
  { value: 'password-reset', label: 'Password reset' },
  { value: 'email-change', label: 'Confirm email change' },
  { value: 'otp', label: 'One-time password (OTP)' },
  { value: 'login-alert', label: 'Login alert' },
]

export default {
  load(ctx) {
    ctx.meta('title', 'Send a test email')
    const system = (name: string) => (name.startsWith('_') ? 1 : 0)
    const names: string[] = ctx.pb().collections.getFullList({ filter: "type = 'auth'", sort: 'name' }).map((c: any) => c.name)
    names.sort((a, b) => system(a) - system(b))
    const fields: Input[] = [
      { key: 'template', label: 'Email', type: 'select', options: templates },
      { key: 'collection', label: 'Of the collection', type: 'select', options: names.map((value) => ({ value })) },
      { key: 'email', label: 'To', type: 'email', required: true },
    ]
    const { collection = '', template = '' } = ctx.req.query()
    return {
      parents: [{ label: 'Sender and server', href: '/_/mail/' }], fields, errors: {},
      values: {
        template: templates.some((t) => t.value === template) ? template : templates[0].value,
        collection: names.includes(collection) ? collection : names[0],
        email: ctx.auth!.email(),
      },
    }
  },
  post(ctx) {
    const { values } = read(ctx, ctx.data.fields, ctx.data.values)
    try {
      ctx.pb().settings.testEmail(values.collection, values.email, values.template)
    } catch (e) {
      const { problem, errors } = refused(e)
      ctx.res.status(400)
      return { values, errors, result: { ok: false, message: [problem, ...Object.values(errors)].join(' ') } }
    }
    return { values, result: { ok: true, message: `Sent to ${values.email}.` } }
  },
} satisfies pages.Handlers
