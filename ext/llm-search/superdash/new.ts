// Makes a bucket.
import { ask, crumbs, href, tell, why } from 'buckets'
import { read, type Input } from 'inputs'

const fields: Input[] = [
  { key: 'name', label: 'Name', type: 'text', required: true, placeholder: 'docs', help: "What your app's code calls it: letters, digits, - and _. It can't be changed later." },
  { key: 'title', label: 'Title', type: 'text' },
  { key: 'description', label: 'What belongs in it', type: 'text', help: 'For whoever fills it.' },
]

export default {
  load(ctx) {
    ctx.meta('title', 'New bucket')
    return { parents: crumbs(), fields, values: {}, errors: {} }
  },
  post(ctx) {
    const { values } = read(ctx, fields, {})
    const again = (more: any) => (ctx.res.status(400), { values, ...more })
    // the contract gives back a bucket that's already there
    if (ask(ctx, 'buckets').buckets.some((b: any) => b.name === values.name)) return again({ problem: "This wasn't saved.", errors: { name: "There's already a bucket with this name." } })
    try {
      tell(ctx, 'ensure', values)
    } catch (e) {
      return again({ problem: why(e) })
    }
    return ctx.res.redirect(href(values.name), { status: 303, flash: `Made ${values.name}.` })
  },
} satisfies pages.Handlers
