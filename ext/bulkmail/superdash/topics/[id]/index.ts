// A topic's name and description.
import { save, shown, type Form } from '../../_private/form'
import { done, record, topics, topicsCrumb } from '../../_private/mail'

const form = (t: any): Form => ({
  collection: topics,
  record: t,
  values: (t) => ({ name: t.name, description: t.description }),
  fields: () => [
    { key: 'name', label: 'Name', type: 'text', required: true, help: 'A renamed topic keeps its campaigns, mail templates and unsubscribes.' },
    { key: 'description', label: 'Description', type: 'text', help: 'Readers see it on their preferences page.' },
  ],
  body: (_, typed) => typed,
})

export default {
  load(ctx) {
    const t = record(ctx, topics, ctx.params.id)
    ctx.meta('title', t.name)
    return { t, parents: [topicsCrumb], ...shown(ctx, form(t)) }
  },
  post: (ctx) => save(ctx, form(ctx.data.t)) ?? done(ctx, topicsCrumb.href, 'Saved.'),
} satisfies pages.Handlers
