// What a campaign says, the values it uses, and what it's about.
import { tab } from '../../_private/campaign'
import { pickTopic, topicFields, topicValues } from '../../_private/mail'
import { rows, typedRows, variables } from '../../_private/variables'

export default tab('', {
  values: (c) => ({ subject: c.subject, html: c.html, rows: rows(c.vars), name: c.name, ...topicValues(c) }),
  load: () => ({ preview: false }), // the form's own button saves first
  fields: (ctx) => [
    { key: 'subject', label: 'Subject', type: 'text' },
    { key: 'html', label: 'Message (HTML)', type: 'code', code: 'html', placeholder: '<p>Hi {{record.name}},</p>' },
    { key: 'name', label: 'Name', type: 'text', required: true, help: 'Only you see it.' },
    ...topicFields(ctx),
  ],
  body(ctx, typed, errors) {
    typed.rows = typedRows(ctx)
    const { vars, wrong } = variables(typed.rows)
    if (wrong.length) errors.variables = wrong.join(' ')
    const about = pickTopic(ctx, typed, errors)
    return { subject: typed.subject, html: typed.html, vars, name: typed.name, ...about }
  },
})
