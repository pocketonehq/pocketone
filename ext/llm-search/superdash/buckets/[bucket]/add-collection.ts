// Follows a collection: ?collection= picks it, then its fields and filter.
import { below, bucket, href, sources, tell, why } from 'buckets'

// the field types whose text can be searched; text and editor fields start ticked
const searchable = ['text', 'editor', 'email', 'url', 'select', 'json']

export default {
  load(ctx) {
    const b = bucket(ctx)
    const collections = ctx.pb().collections.getFullList({ sort: 'name' }).filter((c: any) => !c.system && !c.name.startsWith('_'))
    const collection = collections.find((c: any) => c.name === ctx.req.query('collection'))
    const fields = (collection?.fields ?? []).filter((f: any) => !f.hidden && !f.primaryKey && searchable.includes(f.type))
    return {
      ...below(ctx, b, 'A collection', { label: 'Add', href: href(b.name, 'add') }), collections, collection, fields, filter: '',
      picked: fields.filter((f: any) => !f.system && (f.type === 'text' || f.type === 'editor')).map((f: any) => f.name),
      followed: !!collection && sources(ctx).some((s) => s.name === collection.name),
    }
  },
  post(ctx) {
    const { b, collection } = ctx.data
    if (!collection) throw ctx.httpError(404)
    ctx.req.files('') // reads the form
    const form = ctx.req.event.request.postForm ?? {}
    const picked = [...(form.field ?? [])].map(String), filter = String(form.filter?.[0] ?? '').trim()
    const again = (problem: string) => (ctx.res.status(400), { picked, filter, problem })
    if (!picked.length) return again('Tick at least one field to search.')
    try {
      tell(ctx, 'follow', { bucket: b.name, collection: collection.name, fields: picked, filter })
    } catch (e) {
      return again(why(e))
    }
    return ctx.res.redirect(href(b.name), { status: 303, flash: `Following ${collection.name}. Its records are read in the background.` })
  },
} satisfies pages.Handlers
