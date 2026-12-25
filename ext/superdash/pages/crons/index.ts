import { refused } from 'api'

type Job = { id: string; expression: string }

const own = (j: Job) => j.id.startsWith('__p1_ext_'), system = (j: Job) => j.id.startsWith('__pb')

export const load = (ctx: pages.Context) => {
  const jobs: Job[] = ctx.pb().crons.getFullList()
  return {
    groups: [
      { label: "The app's jobs", jobs: jobs.filter((j) => !own(j) && !system(j)) },
      { label: "Extensions' jobs", jobs: jobs.filter(own) },
      { label: "PocketBase's jobs", jobs: jobs.filter(system) },
    ].filter((g) => g.jobs.length),
  }
}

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
