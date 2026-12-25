// Try a chat: a conversation lives in its page's form, so nothing of it is stored.
import { ask, root } from 'buckets'

export type Turn = { question: string; answer: string; error: string; passages: any[]; costMicroUSD: number }

const system = "You answer questions about the user's own content, using the numbered passages given after each question. " +
  "Cite the passages you use by number, like [1]. If the passages don't answer the question, say so plainly instead of guessing."

const remembered = 'llm_search_chat_model'
export const lastModel = (ctx: pages.Context) => ctx.req.cookie(remembered) ?? ''

/** What the form sent. */
export function sent(ctx: pages.Context): { question: string; model: string; picked: string[]; turns: Turn[] } {
  ctx.req.files('') // reads the form
  const form = ctx.req.event.request.postForm ?? {}
  return { question: String(form.question?.[0] ?? '').trim(), model: String(form.model?.[0] ?? ''), picked: [...(form.bucket ?? [])].map(String), turns: JSON.parse(String(form.turns?.[0] || '[]')) }
}

/** The call to $llm.text for a question: the turns before it, and the best passages of the buckets picked. */
export function request(ctx: pages.Context, { question, model, picked, turns }: ReturnType<typeof sent>) {
  ctx.res.cookie(remembered, model, { path: root, maxAge: 365 * 24 * 3600 })
  return {
    model, system,
    messages: [...turns.filter((t) => t.answer && !t.error).flatMap((t) => [{ role: 'user' as const, content: t.question }, { role: 'assistant' as const, content: t.answer }]), { role: 'user' as const, content: question }],
    enrich: { buckets: picked.length ? picked : ask(ctx, 'buckets').buckets.map((b: any) => b.name), limit: 6 },
  }
}

export const answered = (question: string, r: any): Turn => ({ question, answer: r.text, error: '', passages: r.passages ?? [], costMicroUSD: r.usage?.costMicroUSD ?? 0 })
export const failed = (question: string, e: any): Turn => ({ question, answer: '', error: e.message, passages: [], costMicroUSD: 0 })
