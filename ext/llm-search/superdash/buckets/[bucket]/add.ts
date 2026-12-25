// Adds files and zips. With add.js they go one at a time, asking about each that would replace something, and folders can
// be added too. Without it they go in one form.
import { bucket, bucketTab, href, own, replaces, sources, why } from 'buckets'

export default {
  load: (ctx) => bucketTab(ctx, bucket(ctx), 'Add'),
  post(ctx) {
    const { b } = ctx.data
    const script = ctx.req.header('Accept') === 'application/json'
    const files = ctx.req.files('file'), sure = ctx.req.body().sure === 'on'
    const there = sources(ctx), added: string[] = [], more: string[] = [], questions: string[] = []
    for (const f of files) {
      const question = sure ? '' : replaces(there, f.originalName)
      if (question) {
        questions.push(question)
        continue
      }
      try {
        ctx.pb().send(own + 'upload', { method: 'POST', body: { bucket: b.name, sure, file: f } })
        added.push(f.originalName)
      } catch (e: any) {
        if (e.response?.code === 'duplicate') questions.push(why(e) + ' Add it again anyway?')
        else more.push(`${f.originalName}: ${why(e)}`)
      }
    }
    if (script) return ctx.res.json(more.length ? 400 : questions.length ? 409 : 200, { message: [...more, ...questions].join(' ') })
    if (added.length && !more.length && !questions.length) return ctx.res.redirect(href(b.name), { status: 303, flash: `Added ${added.join(', ')}.` })
    ctx.res.status(400)
    return { problem: !files.length ? 'Choose a file.' : (added.length ? `Added ${added.join(', ')}. ` : '') + "These weren't added:", more: [...more, ...questions], ask: questions.length > 0 }
  },
} satisfies pages.Handlers
