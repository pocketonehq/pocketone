import { saved } from './_private/llm'

export const load = (ctx: pages.Context) => ({ saved: saved(ctx) })
