// Questions answered from buckets, as the app's pages would ask them. With chat.js the answer appears as it's written
// (answer.ts); without it, the page comes back with the answer.
import { ask, tabs } from 'buckets'
import { answered, failed, lastModel, request, sent } from 'conversation'
import { models, none } from 'models'

export default {
  load(ctx) {
    ctx.meta('title', 'Try a chat')
    const buckets = ask(ctx, 'buckets').buckets
    // $llm is the LLM extension's
    const list = typeof $llm === 'undefined' ? none('no extension in this app provides llm.text/v1') : models(ctx, 'llm.text/v1')
    const last = lastModel(ctx)
    return {
      tabs: tabs('Try a chat'), buckets, list, picked: ctx.req.query('bucket', { all: true }), turns: [], question: '',
      model: list.models.some((m) => m.id === last) ? last : list.models[0]?.id ?? '',
    }
  },
  async post(ctx) {
    const form = sent(ctx)
    if (!form.question) return (ctx.res.status(400), { ...form, problem: 'Write a question.' })
    let turn
    try {
      turn = answered(form.question, await $llm.for(ctx).text.completeAsync(request(ctx, form)))
    } catch (e) {
      ctx.res.status(400)
      return { ...form, turns: [...form.turns, failed(form.question, e)] }
    }
    return { ...form, turns: [...form.turns, turn], question: '' }
  },
} satisfies pages.Handlers
