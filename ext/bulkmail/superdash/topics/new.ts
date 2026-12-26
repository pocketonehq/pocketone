// Adds a topic, after the others.
import { refused } from 'api'
import { done, topics, topicsCrumb } from '../_private/mail'

export default {
  load(ctx) {
    ctx.meta('title', 'New topic')
    return { parents: [topicsCrumb], name: '', description: '', errors: {} }
  },
  post(ctx) {
    const sent = ctx.req.event.request, typed = { name: sent.postFormValue('name').trim(), description: sent.postFormValue('description').trim() }
    try {
      ctx.pb().collection(topics).create(typed)
    } catch (e) {
      ctx.res.status(400)
      return { ...refused(e), ...typed }
    }
    return done(ctx, topicsCrumb.href, `Added ${typed.name}.`)
  },
} satisfies pages.Handlers
