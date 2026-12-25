// A page for an extension's settings (settings/v1), drawn from the fields it describes. In a plugin:
//
//   index.ts    export default require('settings')('robots-txt')
//   index.ets   <%- include('settings') %>

const api = '/api/_c/settings/v1'

export default (extension: string): pages.Handlers => {
  const get = (ctx: pages.Context) => ({
    info: ctx.pb().send(api, {}).sections.find((s: any) => s.extension === extension),
    values: ctx.pb().send(api + '/get', { query: { extension } }).values,
  })
  return {
    load: (ctx) => ({ settings: get(ctx) }),
    post(ctx) {
      const { info, values } = ctx.data.settings
      const request = ctx.req.event.request
      for (const f of info.fields) {
        const typed = request.postFormValue(f.key) // not ctx.req.body(), which turns "1.0" into a number
        if (f.type === 'bool') values[f.key] = typed === 'on'
        else if (f.type === 'number') values[f.key] = Number(typed)
        else values[f.key] = typed.replace(/\r\n/g, '\n')
      }
      try {
        ctx.pb().send(api + '/save', { method: 'POST', body: { extension, values } })
      } catch (e: any) {
        if (e.status !== 400) throw e
        ctx.res.status(400)
        return { problem: e.response.message }
      }
      ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
    },
  }
}
