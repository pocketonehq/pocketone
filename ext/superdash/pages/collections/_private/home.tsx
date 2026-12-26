// The app's own collections and its newest records on the home page.
import { date, num } from 'api'
import { button, empty, link } from 'ui'
import { locked } from 'superdash'
import { cut, href, labelFields, recordHref, type Collection } from './records'

const shown = 6, most = 10000

/** How many records, up to a limit: counting all of a huge collection takes a while. */
function size(ctx: pages.Context, name: string): string {
  const row = new DynamicModel({ n: 0 }) as any
  ctx.app.db().newQuery(`SELECT COUNT(*) AS n FROM (SELECT 1 FROM {{${name}}} LIMIT ${most + 1})`).one(row)
  return row.n > most ? num(most) + '+' : num(row.n)
}

export default (ctx: pages.Context): superdash.HomeCard => {
  // without views: reading one can take long
  const own = [...ctx.app.findAllCollections()].filter((c) => !c.system && c.type !== 'view')
  const each = own.length > 1 ? 3 : shown // so an import into one doesn't fill the list
  const all = own.map((c) => {
    const fields: any[] = JSON.parse(JSON.stringify(c)).fields
    const created = fields.find((f) => f.type === 'autodate' && f.onCreate && !f.onUpdate)?.name
    // straight from the database: the app's hooks for lists of records aren't run
    const newest = [...ctx.app.findRecordsByFilter(c.name, '', '-@rowid', each)].map((r) => ({ c, r, at: created ? r.getString(created) : '' }))
    return { c, newest, label: labelFields({ fields } as Collection), at: newest[0]?.at ?? '' }
  })
  if (!all.length) {
    return { title: 'Collections', path: '', order: 20, wide: true, content: empty({ title: 'No collections yet.', text: "They hold your app's data.", icon: 'table-2' },
      ...(locked(ctx) ? [] : [button({ label: 'New collection', icon: 'plus', href: '/_/collections/new-collection', 'data-panel': true })])) }
  }
  // the ones in use first
  all.sort((a, b) => (a.at !== b.at ? (a.at < b.at ? 1 : -1) : a.c.name < b.c.name ? -1 : 1))
  const records = all.flatMap(({ newest, label }) => newest.filter((n) => n.at).map((n) => ({ ...n, label })))
    .sort((a, b) => (a.at < b.at ? 1 : a.at > b.at ? -1 : 0)).slice(0, shown)

  const collections = <ul class="rows">
    {all.slice(0, shown).map(({ c }) => <li><span>{link(c.name, href(c))}</span><span>{size(ctx, c.name)}</span></li>)}
    {all.length > shown ? <li><span>{link(`All ${all.length} collections`, '/_/collections/')}</span></li> : ''}
  </ul>
  return {
    title: 'Collections', path: '', order: 20, wide: true,
    content: records.length ? <div class="halves">{collections}<section><h3>Newest records</h3><ul class="rows">
      {records.map(({ c, r, at, label }) => <li><span>{link(cut(label.map((n) => r.getString(n)).filter(Boolean).join(', '), 60) || r.id, recordHref(c, r.id), { 'data-panel': true })}</span><span>{c.name}, {date(at).slice(0, 16)}</span></li>)}
    </ul></section></div> : collections,
  }
}
