// A campaign's variables, as the message's form has them. Each is stored as its value, or as {sql: "…"} for one that a query
// computes when sending starts.
export type Row = { name: string; type: string; value: string }

export const rows = (vars: any): Row[] => Object.entries<any>(vars ?? {}).map(([name, v]) => {
  if (typeof v === 'string') return { name, type: 'text', value: v }
  if (typeof v === 'number') return { name, type: 'number', value: String(v) }
  if (typeof v?.sql === 'string') return { name, type: 'sql', value: v.sql }
  return { name, type: 'json', value: JSON.stringify(v) }
})

/** The rows as they were sent. One without a name and a value is gone. */
export function typedRows(ctx: pages.Context): Row[] {
  const sent = ctx.req.event.request.postForm
  return [...(sent.var_name ?? [])].map((name: string, i: number) => ({ name: name.trim(), type: sent.var_type[i], value: sent.var_value[i].replace(/\r\n?/g, '\n') })).filter((r) => r.name || r.value)
}

/** What to save, and what's wrong with it. */
export function variables(all: Row[]): { vars: any; wrong: string[] } {
  const vars: any = {}, wrong: string[] = []
  for (const { name, type, value } of all) {
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) wrong.push(`"${name}" isn't a name for a variable: use letters, digits and _, starting with a letter.`)
    else if (name in vars || ['record', 'campaign', 'email'].includes(name)) wrong.push(`The name "${name}" is taken.`)
    else if (type === 'number') {
      vars[name] = Number(value)
      if (!value.trim() || !isFinite(vars[name])) wrong.push(`"${name}" needs a number.`)
    } else if (type === 'sql') {
      vars[name] = { sql: value }
      if (!value.trim()) wrong.push(`"${name}" needs a query.`)
    } else if (type === 'json') {
      try {
        vars[name] = JSON.parse(value)
      } catch {
        wrong.push(`"${name}" isn't valid JSON.`)
      }
    } else vars[name] = value
  }
  return { vars, wrong }
}
