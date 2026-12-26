// The form for one permission. It's for one scope, picked by name. A saved one that has several, or one without a name,
// has them as they're written.
import { all, collections, everyone, line, named, scopes, type Row } from './policy'

export const other = '-' // of the list of scopes: one that isn't in it, typed below
export const check = "This wasn't saved. Check the fields below."

type Form = { who: string; where: string; scope: string; reach: string; grants: string }

export function form(ctx: pages.Context, row?: Row) {
  const names = collections(ctx), known = scopes(ctx)
  const only = row?.grants.length === 1 && known.some((s) => s.name === named(known, row.grants[0]).name) ? named(known, row.grants[0]) : undefined
  const who = row?.who ?? names[0] ?? everyone
  return {
    who: [...names, ...(who === everyone || names.includes(who) ? [] : [who])], known, pick: row ? !!only : known.length > 0,
    form: { who, where: row?.where ?? '', scope: only?.name ?? '', reach: only?.wide ? 'all' : '', grants: row?.grants.join('\n') ?? '' } as Form,
    errors: {}, problem: '',
  }
}

/** What was typed, the row it makes, and what's wrong with it. */
export function read(ctx: pages.Context) {
  const typed = (name: string) => ctx.req.event.request.postFormValue(name).trim()
  const form: Form = { who: typed('who'), where: typed('where'), scope: typed('scope'), reach: typed('reach'), grants: typed('grants').replace(/\r\n?/g, '\n') }
  const errors: { [name: string]: string } = {}
  const grants = ctx.data.pick && form.scope !== other ? [form.scope && form.scope + (form.reach === 'all' ? all : '')] : form.grants.split(/[\n,]+/).map((g) => g.trim())
  const row: Row = { who: form.who, where: form.where, grants: grants.filter(Boolean) }
  if (form.where && form.who === everyone) errors.where = 'A filter needs one collection. Choose it above.'
  else if (form.where.includes('=>')) errors.where = "A filter can't have => in it."
  if (!row.grants.length) errors[ctx.data.pick && form.scope !== other ? 'scope' : 'grants'] = 'Choose what they may use.'
  return { form, errors, line: line(row) }
}
/** The API's words for a row that's refused start with its place in the list, which the form doesn't show. */
export const plain = (problem: string, n: number) => problem.replace(`row settings.${n}: `, '').replace(/^./, (c) => c.toUpperCase())
