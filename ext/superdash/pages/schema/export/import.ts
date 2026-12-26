// Collections from JSON: paste it, review what it changes, import it. The text goes along with every step.
import { print, refused } from 'api'
import { count } from '../../collections/_private/schema'
import { all } from '../_private/collections'
import { transfer } from '../_private/tabs'
import { Invalid, merged, otherIds, parse, review, useIds } from '../_private/review'

/** An uploaded file's text. */
function read(file: any): string {
  const from = file.reader.open()
  try {
    return toString(from)
  } finally {
    from.close()
  }
}

export default {
  load(ctx) {
    ctx.meta('title', 'Import')
    return { tabs: transfer('import'), text: '', merge: false, review: null, problem: '', more: [] }
  },
  post(ctx) {
    const [file] = ctx.req.files('file')
    const sent = (name: string): string => ctx.req.event.request.postForm?.[name]?.[0] ?? ''
    const action = sent('action'), merge = sent('mode') === 'merge'
    let text = file ? read(file) : sent('json')
    if (action === 'edit') return { text, merge }

    const old = all(ctx)
    let list: any[]
    try {
      list = parse(text)
    } catch (e) {
      if (!(e instanceof Invalid)) throw e
      ctx.res.status(400)
      return { text, merge, problem: e.message }
    }
    if (action === 'ids') text = JSON.stringify(useIds(old, list), null, 2)
    const send = merge ? merged(old, list) : list
    const { changes, lost } = review(old, send)
    const shown = { text, merge, was: print(old), review: { changes, otherIds: otherIds(old, list), lost: lost.map((l) => ({ ...l, records: l.c.type === 'view' ? 0 : count(ctx, l.c) })) } }
    if (action !== 'import') return shown

    const again = (e: any) => (ctx.res.status(400), { ...shown, ...e })
    if (sent('was') !== shown.was) return again({ problem: "The app's collections changed since you reviewed this. Look at the changes again before you import it." })
    if (lost.length && !sent('lose')) return again({ problem: 'Tick the box to say that the data listed below can be deleted.' })
    try {
      ctx.pb().collections.import(send, true)
    } catch (e) {
      const { problem, errors } = refused(e)
      return again({ problem, more: Object.entries(errors).map(([path, message]) => (path === 'collections' ? message : `${path}: ${message}`)) })
    }
    return ctx.res.redirect('/_/schema/diagram', { status: 303, flash: 'Imported the collections.' })
  },
} satisfies pages.Handlers
