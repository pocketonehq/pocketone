// What a campaign says, and what it's about.
import { tab } from '../../_private/campaign'
import { pickTopic, topicFields, topicValues } from '../../_private/mail'

export default tab('', {
  values: (c) => ({ name: c.name, ...topicValues(c), subject: c.subject, html: c.html }),
  fields: (ctx) => [
    { key: 'name', label: 'Name', type: 'text', required: true },
    ...topicFields(ctx),
    { key: 'subject', label: 'Subject', type: 'text', help: 'Placeholders: {{record.field}}, {{campaign.name}} and your variables.' },
    { key: 'html', label: 'Body (HTML)', type: 'code', help: "{{record.name}} is the recipient's, and any field works. {{if record.field}}…{{else}}…{{end}} blocks, {{topic}}, {{unsubscribe_url}} and {{settings_url}} do too. An unsubscribe footer is added unless it's transactional." },
  ],
  body(ctx, typed, errors) {
    const about = pickTopic(ctx, typed, errors)
    return { name: typed.name, subject: typed.subject, html: typed.html, ...about }
  },
})
