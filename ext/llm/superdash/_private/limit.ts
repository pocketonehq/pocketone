// Adds a limit for ?scope=, or edits the one in the address.
import { refused } from 'api'
import { read, type Input } from 'inputs'
import { kindLabel, limitId, save, saved, type Limit } from './llm'
import { groupOf, metrics, windows } from './limits'

const at = '/_/llm/limits'

export default {
  load(ctx) {
    const now = saved(ctx), id = ctx.params.id
    const old = now.limits.find((l) => limitId(l) === id)
    if (id && !old && ctx.req.method === 'GET') throw ctx.httpError(404)
    // someone else changed the one being edited: the form says whom it's for
    const gone = id && !old ? ctx.req.event.request.postFormValue('for') : ''
    const values = old ?? { scope: gone || (ctx.req.query('scope') ?? 'app'), window: 'day', metric: 'cost', amount: 1, kind: '', model: '' }
    const group = groupOf(values.scope)
    if (!group) throw ctx.httpError(404)
    ctx.meta('title', `${id ? 'Edit' : 'Add'} limit: ${group.title}`)
    const fields: Input[] = [
      { key: 'amount', label: 'At most', type: 'number', required: true, min: 0, help: 'Tokens and calls are whole numbers. 0 refuses every call the limit counts.' },
      { key: 'metric', label: 'Of', type: 'select', options: metrics },
      { key: 'window', label: 'Per', type: 'select', options: windows },
    ]
    if (group.scopes.length > 1) {
      fields.unshift({ key: 'scope', label: 'Who', type: 'select', options: group.scopes, help: 'Guests can start over by clearing their cookies, so only a limit for all of them together caps what they spend.' })
    }
    const more: Input[] = [
      { key: 'kind', label: 'Count only this kind', type: 'select', options: [{ value: '', label: 'Every kind' }, ...now.kinds.map((k) => ({ value: k, label: kindLabel(k) }))] },
      { key: 'model', label: 'Count only this model', type: 'text', placeholder: 'Every model', help: 'As provider/model.' },
    ]
    return { parents: [{ label: 'Limits', href: at }], now, old, values, fields, more, errors: {}, problem: '' }
  },
  post(ctx) {
    const { now, old, fields, more } = ctx.data
    const { values, errors } = read(ctx, [...fields, ...more], ctx.data.values)
    const refuse = (problem: string) => (ctx.res.status(400), { values, errors, problem })
    if (Object.keys(errors).length) return refuse("This wasn't saved. Check the fields below.")
    if (ctx.params.id && !old) return refuse('This limit was changed or removed somewhere else since you opened it. Go back to Limits and look at it again.')
    try {
      save(ctx, { ...now, limits: old ? now.limits.map((l: Limit) => (l === old ? values : l)) : [...now.limits, values] })
    } catch (e) {
      return refuse(refused(e).problem.replace(/^limit \d+: /i, '')) // its place in the list isn't on the page
    }
    return ctx.res.redirect(at, { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
