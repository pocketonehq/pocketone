// A source in its bucket's table: its row's cells. Refresh is sent by the page's form with id="refresh".
import { num, size } from 'api'
import { about, href, oneDocument, reads, refreshes, replaceable, sourceHref, sourceState } from 'buckets'
import State from 'state'
import { button, link, menu } from 'ui'

export default ({ s, model }: { s: any; model: string }) => [
  <>
    {link(s.name, sourceHref(s), oneDocument(s) ? { 'data-panel': 'wide' } : {})}
    <br />
    <small>{about(s)}{reads(s).map((r) => <> · <span title={r.at}>{r.text}</span></>)}</small>
  </>,
  <>{num(s.documents)}<br /><small>{size(s.bytes)}</small></>,
  <State {...sourceState(s, model)} />,
  menu({ title: `More for ${s.name}` },
    refreshes[s.kind] ? button({ label: 'Refresh', icon: 'refresh-cw', form: 'refresh', name: 'source', value: s.name, title: refreshes[s.kind], disabled: s.status === 'reading' }) : null,
    replaceable(s) ? button({ label: 'New version', icon: 'upload', href: href(s.bucket, 'replace', { source: s.name }), 'data-panel': true }) : null,
    button({ label: 'Remove', icon: 'trash-2', danger: true, href: href(s.bucket, 'remove', { source: s.name }), 'data-panel': 'small' })),
]
