// What a mail template says, and what it's about.
import { save, shown, type Form } from '../../_private/form'
import { done, pickTopic, templates, topicFields, topicValues } from '../../_private/mail'
import { act, template } from '../../_private/template'

const form = (t: any): Form => ({
  collection: templates,
  record: t,
  values: (t) => ({ name: t.name, ...topicValues(t), subject: t.subject, html: t.html, vars: JSON.stringify(t.vars ?? {}, null, 2) }),
  fields: (ctx) => [
    { key: 'name', label: 'Name', type: 'text', required: true, help: 'What code sends it by. After a rename, change the code too.' },
    ...topicFields(ctx),
    { key: 'subject', label: 'Subject', type: 'text', help: 'Placeholders: {{record.field}}, {{email}} and the vars.' },
    { key: 'html', label: 'Body (HTML)', type: 'code', help: "{{if record.field}}…{{else}}…{{end}} blocks work too. An unsubscribe footer is added unless it's transactional." },
    { key: 'vars', label: 'Default vars (JSON)', type: 'code', help: "What {{name}} is when a send doesn't say." },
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
    return { ...page, ...shown(ctx, form(page.t)) }
  },
  post: (ctx) => act(ctx) ?? save(ctx, form(ctx.data.t)) ?? done(ctx, ctx.req.url.pathname, 'Saved.'),
} satisfies pages.Handlers
