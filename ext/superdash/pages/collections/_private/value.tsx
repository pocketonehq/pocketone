// A field's value in a table. A component, not a partial: a page of records has over a thousand of them.
import { badge, icon } from 'ui'
import { collections, cut, files, label, list, mapHref, recordHref, text, type Collection, type Field } from './records'

type Props = { ctx: pages.Context; c: Collection; f: Field; rec: any; full?: boolean }

// The markup around it escapes a value that's plain text.
export default (props: Props) => <>{value(props)}</>

function value({ ctx, c, f, rec, full }: Props) {
  const v = rec[f.name]
  const short = (s: string) => (full ? s : cut(s))
  switch (f.type) {
    case 'relation': {
      const ids = list(v)
      if (!ids.length) return ''
      const to = collections(ctx).find((x) => x.id === f.collectionId)!
      const found = list(rec.expand?.[f.name])
      const shown = full ? ids : ids.slice(0, 5)
      return <>{shown.map((id, i) => {
        const r = found.find((r) => r.id === id)
        return <>{i ? ', ' : ''}<a href={recordHref(to, id)} data-panel={!full}>{r ? label(to, r) : id}</a></>
      })}{ids.length > shown.length ? ', …' : ''}</>
    }
    case 'file':
      return <>{files(ctx, c, f, rec).map((file) => <><a class="file" href={file.url} target="_blank" rel="noopener">
        {file.thumb ? <img src={file.thumb} alt={file.name} title={file.name} loading="lazy" /> : short(file.name)}</a> </>)}</>
    case 'url':
      return /^https?:\/\//i.test(v) ? <a href={v} target="_blank" rel="noopener noreferrer">{short(v)}</a> : short(v)
    case 'date':
    case 'autodate':
      return v ? <time datetime={v} title={v}>{v.slice(0, 19)}</time> : ''
    case 'geoPoint':
      return full ? <a href={mapHref(v)} target="_blank" rel="noopener noreferrer">{v.lat}, {v.lon}</a> : `${v.lat}, ${v.lon}`
    case 'editor':
      return full ? <textarea class="code" rows={5} readonly data-code="html" data-html="full" data-css={ctx.asset('/collections/editor.css')} aria-label={f.name}>{v}</textarea> : cut(v.replace(/<[^>]*>/g, ' ').replace(/&nbsp;/g, ' ').replace(/\s+/g, ' ').trim())
    case 'bool':
      return v ? icon('check', 'true') : <small>{icon('minus', 'false')}</small>
    case 'select':
      return <>{list(v).map((x, i) => <>{i ? ' ' : ''}{badge(x)}</>)}</>
    default:
      return short(text(v))
  }
}
