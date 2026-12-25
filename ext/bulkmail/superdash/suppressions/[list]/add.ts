// Puts an address on a list.
import { refused } from 'api'
import { read } from 'inputs'
import { done } from '../../_private/mail'
import { crumbs, inputs, listHref, listOf } from '../../_private/lists'

export default {
  load(ctx) {
    const list = listOf(ctx)
    ctx.meta('title', list.name === 'topics' ? 'Unsubscribe from a topic' : 'Add address')
    return { list, parents: crumbs(list), fields: inputs(ctx, list), values: list.name === 'topics' ? { email: '', topic: '' } : { email: '', reason: 'manual' }, errors: {} }
  },
  post(ctx) {
    const { list, fields, values: empty } = ctx.data, { values } = read(ctx, fields, empty)
    try {
      ctx.pb().collection(list.collection).create({ ...values, source: 'dashboard' })
    } catch (e) {
      ctx.res.status(400)
      return { ...refused(e), values }
    }
    return done(ctx, listHref(list), `Added ${values.email}.`)
  },
} satisfies pages.Handlers
