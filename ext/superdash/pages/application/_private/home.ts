// What the home page says when links in the app's emails lead nowhere.

const local = (url: string) => /^(https?:\/\/)?(localhost|127\.[\d.]+|0\.0\.0\.0|\[::1\]|[^/:]+\.localhost)([:/]|$)/i.test(url)

export default (ctx: pages.Context) => {
  const url = ctx.app.settings().meta.appURL
  // on the developer's own computer that address is right
  if ((url && !local(url)) || local(ctx.req.event.request.host)) return
  return { todo: true, title: "Set the app's address", path: '', order: 10, content: url ? `Links in its emails lead to ${url}.` : "Links in its emails don't work without one." }
}
