import { date, refused } from 'api'
import { next, words } from './_private/cron'

type Job = { id: string; expression: string }

// What the usual jobs do. PocketBase and the extensions name them; any other is shown by its id.
const known: { [id: string]: string } = {
  __pbAutoBackup__: 'Make a backup',
  __pbDBOptimize__: 'Tidy up the databases',
  __pbLogsCleanup__: 'Delete old logs',
  __pbMFACleanup__: 'Delete expired sign-ins that wait for a second step',
  __pbOTPCleanup__: 'Delete expired one-time passwords',
  __pbRateLimitersCleanup__: 'Forget old rate limit counts',
  '__p1_ext_api-tokens_cleanup__': 'Delete expired API tokens',
  __p1_ext_billing_reconcile__: 'Check purchases with the payment processors',
  '__p1_ext_llm-search_refresh__': 'Read changed search sources again',
  __p1_ext_llm_ledger_prune__: 'Delete old records of AI calls',
  '__p1_ext_oauth-server_cleanup__': 'Delete expired OAuth codes and tokens',
}

/** What a job does, and whose it is: __p1_ext_<extension>_<job>__, __pb<Job>__, or any other id for the app's own. */
function about({ id }: Job): { name: string; from: string; order: number } {
  const [, extension, job] = /^__p1_ext_([^_]+)_(.+?)_*$/.exec(id) ?? []
  if (extension) return { name: known[id] ?? sentence(job), from: extension, order: 1 }
  if (id.startsWith('__pb')) return { name: known[id] ?? sentence(id.replace(/^__pb|_+$/g, '').replace(/([a-z])([A-Z])/g, '$1 $2')), from: 'PocketBase', order: 2 }
  return { name: id, from: 'Your app', order: 0 }
}
const sentence = (s: string) => s.replace(/[_-]+/g, ' ').replace(/^./, (c) => c.toUpperCase())

function schedule(expression: string): string {
  const said = words(expression), at = said ? undefined : next(expression)
  return said || (at ? `Next: ${date(at.toISOString()).slice(0, 16)} UTC` : 'Never')
}

export const load = (ctx: pages.Context) => ({
  jobs: ctx.pb().crons.getFullList().map((j: Job) => ({ ...j, ...about(j), schedule: schedule(j.expression) }))
    .sort((a: any, b: any) => a.order - b.order || (a.from + a.name).localeCompare(b.from + b.name)),
})

export const post = (ctx: pages.Context) => {
  const id = ctx.req.event.request.postFormValue('id')
  try {
    ctx.pb().crons.run(id)
  } catch (e) {
    ctx.res.status(400)
    return { problem: refused(e).problem }
  }
  return ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: `Started ${id}.` })
}
