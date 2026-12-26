// Adds a campaign, a draft: its name and what it's about. The rest is on its own pages.
import { refused } from 'api'
import { read } from 'inputs'
import { campaignHref, campaigns, campaignsCrumb, pickTopic, topicFields } from '../_private/mail'

export default {
  load(ctx) {
    ctx.meta('title', 'New campaign')
    return {
      parents: [campaignsCrumb], errors: {}, values: { name: '', topic: '', new_topic: '' },
      fields: [{ key: 'name', label: 'Name', type: 'text', required: true, placeholder: 'July news', help: 'Only you see it.' }, ...topicFields(ctx)],
    }
  },
  post(ctx) {
    const { values, errors } = read(ctx, ctx.data.fields, ctx.data.values)
    const again = (more: any) => (ctx.res.status(400), { values, errors, fields: [ctx.data.fields[0], ...topicFields(ctx)], ...more })
    if (!values.name) errors.name = 'Name it.'
    const about = pickTopic(ctx, values, errors)
    if (Object.keys(errors).length) return again({ problem: "This wasn't added. Check the fields below." })
    try {
      const c = ctx.pb().collection(campaigns).create({ name: values.name, ...about, status: 'draft', audience: { collection: 'users', filter: 'verified = true', email_field: 'email' }, vars: {} })
      return ctx.res.redirect(campaignHref(c.id), 303)
    } catch (e) {
      return again(refused(e))
    }
  },
} satisfies pages.Handlers
