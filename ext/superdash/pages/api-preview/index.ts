// A collection's API is one of its tabs, so a collection is chosen in their list.
export const get = (ctx: pages.Context) => ctx.res.redirect('/_/collections/')
