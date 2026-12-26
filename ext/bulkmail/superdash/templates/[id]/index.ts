// What a mail template says, and what it's about.
import { save, shown, type Form } from '../../_private/form'
import { done, open, pickTopic, templateHref, templates, templateSends, topicFields, topicValues, total } from '../../_private/mail'
import { act, template } from '../../_private/template'

const form = (t: any): Form => ({
  collection: templates,
  record: t,
  values: (t) => ({ subject: t.subject, html: t.html, vars: JSON.stringify(t.vars ?? {}, null, 2), name: t.name, ...topicValues(t) }),
  fields: (ctx) => [
    { key: 'name', label: 'Name', type: 'text', required: true, help: 'What your code sends it by. After a rename, change the code too.' },
    ...topicFields(ctx),
    { key: 'subject', label: 'Subject', type: 'text' },
    { key: 'html', label: 'Message (HTML)', type: 'code', code: 'html', placeholder: '<p>Hi {{record.name}},</p>' },
    { key: 'vars', label: 'Default values (JSON)', type: 'code', code: 'json', help: "What a value such as {{name}} is when the code that sends it doesn't say." },
  ],
  body(ctx, typed, errors) {
    let vars: any
    try {
      vars = JSON.parse(typed.vars.trim() || '{}')
      if (!vars || typeof vars !== 'object' || Array.isArray(vars)) errors.vars = 'Default vars must be an object, such as {"name": "value"}.'
    } catch {
      errors.vars = "Default vars aren't valid JSON."
    }
    const about = pickTopic(ctx, typed, errors)
    return { name: typed.name, subject: typed.subject, html: typed.html, vars, ...about }
  },
})

export default {
  load(ctx) {
    const page = template(ctx, '')
    return { ...page, ...shown(ctx, form(page.t)), sent: total(ctx, templateSends, 'template = {:id}', { id: page.t.id }) }
  },
  post(ctx) {
    const { t } = ctx.data, action = ctx.req.event.request.postFormValue('action')
    return act(ctx) ?? save(ctx, form(t)) ?? (action.startsWith('preview') ? open(ctx, action, 'preview', templateHref(t.id, 'preview')) : done(ctx, ctx.req.url.pathname, 'Saved.'))
  },
} satisfies pages.Handlers
