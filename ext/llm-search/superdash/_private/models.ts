// The models that llm.embed/v1 or llm.text/v1 lists, and which providers couldn't be asked. A provider is asked when its
// list isn't cached, so a page that can do without it loads the notice on its own (notice.ts).
import { why } from 'buckets'

export type Models = { models: any[]; failed: { provider: string; error: string }[]; setupUrl: string; error: string }

export function models(ctx: pages.Context, contract: 'llm.embed/v1' | 'llm.text/v1'): Models {
  try {
    const { models, failed = [], setupUrl = '' } = ctx.pb().send(`/api/_c/${contract}/models`, {})
    return { models, failed, setupUrl, error: '' }
  } catch (e: any) {
    return none(e.status === 404 ? `no extension in this app provides ${contract}` : why(e))
  }
}
export const none = (error: string): Models => ({ models: [], failed: [], setupUrl: '', error })

/** A model with its price, for a list to choose from. */
export function modelLabel(m: any): string {
  const p = (m.prices ?? []).find((x: any) => /token/i.test(x.unit))
  return (m.name || m.id) + (p ? ` ($${p.usd} per ${p.unit})` : '')
}
