// The collections' names, for the layout's "Go to".
export default {
  get: (ctx) => ctx.res.json([...ctx.app.findAllCollections()].sort((a, b) => Number(a.system) - Number(b.system) || (a.name < b.name ? -1 : 1)).map((c) => c.name)),
} satisfies pages.Handlers
