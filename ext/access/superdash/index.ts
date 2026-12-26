// Who may do what, one row for each permission. A switch works at once.
import { home, named, parse, policy, save, scopes } from './_private/policy'

export default {
  load(ctx) {
    const { given, own } = policy(ctx), all = scopes(ctx)
    const words = (r: { grants: string[] }) => ({ ...r, grants: r.grants.map((g) => named(all, g)) })
    return { given: given.map(words), own: own.map((l) => words(parse(l))) }
  },
  post(ctx) {
    const sent = ctx.req.event.request, on = sent.postFormValue('on'), key = on || sent.postFormValue('off')
    if (!ctx.data.given.some((r: any) => r.key === key)) throw ctx.httpError(404)
    const problem = save(ctx, { [key]: !!on })
    return problem ? { problem } : ctx.res.redirect(home, { status: 303, flash: on ? 'Turned on.' : 'Turned off.' })
  },
} satisfies pages.Handlers
