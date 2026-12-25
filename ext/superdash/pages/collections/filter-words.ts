// What a filter, a rule or a view's query can name, for the suggestions while one is typed (words.js). A collection's name
// can't have a -, so this address is never one's.
import { collections, many } from './_private/records'

export const get = (ctx: pages.Context) =>
  ctx.res.json(collections(ctx).map((c) => ({
    id: c.id, name: c.name, auth: c.auth, system: c.system,
    fields: c.fields.filter((f) => f.type !== 'password').map((f) => ({ name: f.name, type: f.type, to: f.collectionId, many: many(f) })),
  })))
