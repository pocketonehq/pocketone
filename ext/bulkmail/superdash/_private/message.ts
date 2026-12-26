// A message's HTML, as a document of its own. The dashboard's policy allows no inline styles, and a message
// is mostly the first and could hold anything, so it's a document under a policy of its own: "sandbox" gives it no
// scripts, no forms and an origin apart from the app's, so it can't reach the dashboard or its session. Pictures load. Only
// the app's own pages can show it in a frame (message.ets).
export function show(ctx: pages.Context, html: string) {
  ctx.res.header('Content-Security-Policy', "sandbox allow-popups allow-popups-to-escape-sandbox; default-src 'none'; img-src https: http: data:; style-src 'unsafe-inline'; form-action 'none'; base-uri 'none'; frame-ancestors 'self'")
  ctx.res.header('Referrer-Policy', 'no-referrer')
  return ctx.res.html('<!doctype html><meta charset="utf-8"><title>Preview</title>' + html)
}

export const plain = (text: string) => `<pre>${text.replace(/&/g, '&amp;').replace(/</g, '&lt;')}</pre>`
