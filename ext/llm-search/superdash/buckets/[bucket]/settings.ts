// A bucket's title, description and limits.
import { meanwhile, print } from 'api'
import { bucket, bucketTab, href, tell, why } from 'buckets'
import { read, type Input } from 'inputs'

const fields: Input[] = [
  { key: 'title', label: 'Title', type: 'text' },
  { key: 'description', label: 'What belongs in it', type: 'text', help: 'For whoever fills it.' },
  { key: 'maxDocuments', label: 'Most documents', type: 'number', min: 0, help: '0 is no limit.' },
  { key: 'maxMB', label: 'Most text (MB)', type: 'number', min: 0, help: '0 is no limit.' },
]
const MB = 1 << 20

export default {
  load(ctx) {
    const b = bucket(ctx), { title, description, maxDocuments, maxBytes } = b
    return { ...bucketTab(ctx, b, 'Settings'), fields, errors: {}, was: print([title, description, maxDocuments, maxBytes]), values: { title, description, maxDocuments, maxMB: Math.round(maxBytes / MB) } }
  },
  post(ctx) {
    const { b, was, values: saved } = ctx.data
    const { values, errors } = read(ctx, fields, saved)
    const again = (problem: string) => (ctx.res.status(400), { values, errors, problem })
    if (Object.keys(errors).length) return again("This wasn't saved. Check the fields below.")
    if (ctx.req.event.request.postFormValue('was') !== was) return again(meanwhile)
    const { title, description, maxDocuments, maxMB } = values
    try {
      tell(ctx, 'update', { name: b.name, title, description, maxDocuments: Math.trunc(maxDocuments), ...(maxMB === saved.maxMB ? {} : { maxBytes: Math.trunc(maxMB * MB) }) })
    } catch (e) {
      return again(why(e))
    }
    return ctx.res.redirect(href(b.name, 'settings'), { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
