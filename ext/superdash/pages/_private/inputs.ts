// Forms drawn from a list of fields. settings.ts (an extension's settings) and appsettings.ts (PocketBase's) are made of
// this; a page with a form of its own can use it too:
//
//   const fields: Input[] = [{ key: 'name', label: 'Name', type: 'text', required: true }]
//   load: { fields, values, errors: {} }          <%- include('inputs', { fields, values, errors }) %>
//   post: const { values, errors } = read(ctx, fields, ctx.data.values)

export type Input = {
  key: string // the input's name; appsettings.ts takes a path, such as smtp.host
  label: string
  type: 'text' | 'textarea' | 'code' | 'lines' | 'secret' | 'bool' | 'number' | 'select' | 'url' | 'email' | 'date' | 'color' | 'readonly' | 'heading'
  code?: 'sql' | 'filter' | 'json' | 'html' // colors a code input, on a page that has include('code')
  help?: string
  placeholder?: string
  options?: { value: string; label?: string }[] // of a select; the suggested ones of a color
  required?: boolean
  showIf?: string // the key of a bool: shown while it's on
  onRemove?: string // what stops working without a secret
  min?: number
  max?: number
}

/** What was typed, on top of the values the form was drawn from. A secret left empty is '', which keeps the saved one, and
 * null when it's to be removed. Inputs the form didn't have keep their value. */
export function read(ctx: pages.Context, fields: Input[], values: any): { values: any; errors: { [key: string]: string } } {
  ctx.req.files('') // reads the form
  const sent = ctx.req.event.request.postForm ?? {}
  const out = { ...values }, errors: { [key: string]: string } = {}
  for (const f of fields) {
    const s = String(sent[f.key]?.[0] ?? '').replace(/\r\n?/g, '\n') // a browser sends every line break as \r\n
    if (f.type === 'heading' || f.type === 'readonly') continue
    if (f.type === 'bool') {
      if (sent['has.' + f.key]) out[f.key] = s === 'on'
      continue
    }
    if (!sent[f.key]) continue
    switch (f.type) {
      case 'number': {
        const n = Number(s)
        if (isFinite(n)) out[f.key] = n
        else {
          out[f.key] = s
          errors[f.key] = 'This must be a number.'
        }
        break
      }
      case 'lines': out[f.key] = s.split('\n').map((x) => x.trim()).filter(Boolean); break
      case 'secret': out[f.key] = s ? s : sent['remove.' + f.key] ? null : ''; break
      case 'textarea':
      case 'code': out[f.key] = s; break
      default: out[f.key] = s.trim()
    }
  }
  return { values: out, errors }
}
