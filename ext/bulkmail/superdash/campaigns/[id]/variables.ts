// A campaign's variables. Each is stored as its value, or as {sql: "…"} for one that a query computes when sending starts.
import { meanwhile, print, refused } from 'api'
import { act, campaign } from '../../_private/campaign'
import { campaigns, done } from '../../_private/mail'

type Row = { name: string; type: string; value: string }

const rows = (c: any): Row[] => Object.entries<any>(c.vars ?? {}).map(([name, v]) => {
  if (typeof v === 'string') return { name, type: 'text', value: v }
  if (typeof v === 'number') return { name, type: 'number', value: String(v) }
  if (typeof v?.sql === 'string') return { name, type: 'sql', value: v.sql }
  return { name, type: 'json', value: JSON.stringify(v) }
})

function variables(all: Row[]): { vars: any; more: string[] } {
  const vars: any = {}, more: string[] = []
  for (const { name, type, value } of all) {
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) more.push(`"${name}" isn't a name for a variable: use letters, digits and _, starting with a letter.`)
    else if (name in vars || ['record', 'campaign', 'email'].includes(name)) more.push(`The name "${name}" is taken.`)
    else if (type === 'number') {
      vars[name] = Number(value)
      if (!value.trim() || !isFinite(vars[name])) more.push(`"${name}" needs a number.`)
    } else if (type === 'sql') {
      vars[name] = { sql: value }
      if (!value.trim()) more.push(`"${name}" needs a query.`)
    } else if (type === 'json') {
      try {
        vars[name] = JSON.parse(value)
      } catch {
        more.push(`"${name}" isn't valid JSON.`)
      }
    } else vars[name] = value
  }
  return { vars, more }
}

export default {
  load(ctx) {
    const page = campaign(ctx, 'variables')
    return { ...page, fields: [], rows: rows(page.c), was: print(page.c.vars) }
  },
  post(ctx) {
    const acted = act(ctx)
    if (acted) return acted
    const { c, was, locked } = ctx.data
    const sent = ctx.req.event.request.postForm ?? {}
    const typed: Row[] = [...(sent.name ?? [])].map((name: string, i: number) => ({ name: name.trim(), type: sent.type[i], value: sent.value[i].replace(/\r\n?/g, '\n') })).filter((r) => r.name || r.value)
    const again = (problem: string, more: string[] = []) => (ctx.res.status(400), { problem, more, ...(locked ? {} : { rows: typed }) })
    if (locked) return again("This wasn't saved. " + locked)
    if (sent.was?.[0] !== was) return again(meanwhile)
    const { vars, more } = variables(typed)
    if (more.length) return again("This wasn't saved.", more)
    try {
      ctx.pb().collection(campaigns).update(c.id, { vars })
    } catch (e) {
      const { problem, errors } = refused(e)
      return again(problem, Object.values(errors))
    }
    return done(ctx, ctx.req.url.pathname, 'Saved.')
  },
} satisfies pages.Handlers
