// What the home page says when the app's mail isn't set up.

/** Whether the host sends the mail of an app without a server of its own (ext/mailrelay). */
function relayed(ctx: pages.Context): boolean {
  // asking an app without it would put an error in its logs
  if (![...ctx.req.event.get('superdash').folders].some((f: string) => f.startsWith('mailrelay/'))) return false
  return ctx.pb().send('/api/_c/settings/v1/get', { query: { extension: 'mailrelay' } }).values.active
}

export default (ctx: pages.Context) => {
  const { smtp, meta } = ctx.app.settings()
  const todo = (label: string, why: string) => ({ todo: true, title: label, path: '', order: 20, content: why })
  if (!smtp.enabled) return relayed(ctx) ? undefined : todo('Set up mail', 'Without a mail server, password resets and other emails may not arrive.')
  if (/@example\.(com|org|net)$/i.test(meta.senderAddress)) return todo("Set the sender's address", `Emails are sent from ${meta.senderAddress}, which isn't yours.`)
}
