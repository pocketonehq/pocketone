// Adds pasted text.
import { below, bucket, href, replaces, sources, tell, why } from 'buckets'
import { read, type Input } from 'inputs'

const fields: Input[] = [
  { key: 'name', label: 'Name', type: 'text', required: true, placeholder: 'characters.md', help: 'Text named .md is split at its headings.' },
  { key: 'text', label: 'Text', type: 'textarea', required: true },
]

export default {
  load(ctx) {
    const b = bucket(ctx)
    return { ...below(ctx, b, 'Paste text', { label: 'Add', href: href(b.name, 'add') }), fields, values: {}, errors: {} }
  },
  post(ctx) {
    const { b } = ctx.data, { values } = read(ctx, fields, {})
    const again = (more: any) => (ctx.res.status(400), { values, ...more })
    const question = replaces(sources(ctx), values.name)
    if (question && ctx.req.event.request.postFormValue('sure') !== values.name) return again({ question })
    try {
      tell(ctx, 'add', { bucket: b.name, name: values.name, text: values.text, kind: 'text' })
    } catch (e) {
      return again({ problem: why(e) })
    }
    return ctx.res.redirect(href(b.name), { status: 303, flash: `Added ${values.name}.` })
  },
} satisfies pages.Handlers
