// Adds a mail template: the name code sends it by, and what it's about. The rest is on its own page.
import { refused } from 'api'
import { read } from 'inputs'
import { pickTopic, templateHref, templates, templatesCrumb, topicFields } from '../_private/mail'

export default {
  load(ctx) {
    ctx.meta('title', 'New mail template')
    return {
      parents: [templatesCrumb], errors: {}, values: { name: '', topic: '', new_topic: '' },
      fields: [{ key: 'name', label: 'Name', type: 'text', required: true, placeholder: 'welcome', help: 'What your code sends it by.' }, ...topicFields(ctx)],
    }
  },
  post(ctx) {
    const { values, errors } = read(ctx, ctx.data.fields, ctx.data.values)
    const again = (more: any) => (ctx.res.status(400), { values, errors, fields: [ctx.data.fields[0], ...topicFields(ctx)], ...more })
    if (!values.name) errors.name = 'Name it.'
    const about = pickTopic(ctx, values, errors)
    if (Object.keys(errors).length) return again({ problem: "This wasn't added. Check the fields below." })
    try {
      return ctx.res.redirect(templateHref(ctx.pb().collection(templates).create({ name: values.name, ...about, vars: {} }).id), 303)
    } catch (e) {
      return again(refused(e))
    }
  },
} satisfies pages.Handlers
