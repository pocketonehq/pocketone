// Asks before a topic is deleted, with its unsubscribes.
import { count } from 'api'
import { campaigns, done, no, record, templates, topics, topicsCrumb, total, unsubscribes } from '../../_private/mail'

export default {
  load(ctx) {
    const t = record(ctx, topics, ctx.params.id), n = (collection: string) => total(ctx, collection, 'topic = {:id}', { id: t.id })
    ctx.meta('title', 'Delete topic')
    const inCampaigns = n(campaigns), inTemplates = n(templates)
    const used = [inCampaigns && count(inCampaigns, 'campaign'), inTemplates && count(inTemplates, 'mail template')].filter(Boolean).join(' and ')
    return { t, gone: n(unsubscribes), problem: used && `${t.name} is the topic of ${used}. Give them another one to delete it.`, parents: [topicsCrumb, { label: t.name, href: '/_/bulkmail/topics/' + t.id }] }
  },
  post(ctx) {
    if (ctx.data.problem) return ctx.res.status(400), {}
    try {
      ctx.pb().collection(topics).delete(ctx.data.t.id)
    } catch (e) {
      return no(ctx, e)
    }
    return done(ctx, topicsCrumb.href, `Deleted ${ctx.data.t.name}.`)
  },
} satisfies pages.Handlers
