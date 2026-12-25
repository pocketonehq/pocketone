// Streams the answer to a question to chat.js: a text event for each piece, then done with the turn and its HTML.
import { answered, failed, request, sent } from 'conversation'
import Turn from 'turn'

export default {
  async post(ctx) {
    const form = sent(ctx)
    const call = request(ctx, form) // sets a cookie, so before the stream starts
    const stream = ctx.res.sse({ keepAlive: 15 })
    let turn
    try {
      turn = answered(form.question, await $llm.for(ctx).text.streamAsync(call, (text) => stream.send('text', { text })))
    } catch (e) {
      turn = failed(form.question, e)
    }
    stream.send('done', { turn, html: String(Turn(turn)) })
    stream.close()
  },
} satisfies pages.Handlers
