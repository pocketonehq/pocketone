// A source in its bucket's table: its row's cells. Refresh is sent by the page's form with id="refresh".
import { num, size } from 'api'
import { about, href, reads, refreshes, replaceable, sourceState } from 'buckets'
import State from 'state'
import { button, link } from 'ui'

export default ({ s, model }: { s: any; model: string }) => [
  <>
    {link(s.name, href(s.bucket, 'documents', { source: s.name }))}
    <br />
    <small>{about(s)}{reads(s).map((r) => <> · <span title={r.at}>{r.text}</span></>)}</small>
  </>,
  num(s.documents),
  size(s.bytes),
  <State {...sourceState(s, model)} />,
  <>
    {refreshes[s.kind] ? button({ label: 'Refresh', icon: 'refresh-cw', small: true, form: 'refresh', name: 'source', value: s.name, title: refreshes[s.kind], 'aria-label': `Refresh ${s.name}`, disabled: s.status === 'reading' }) : null}{' '}
    {replaceable(s) ? button({ label: 'New version', icon: 'upload', small: true, href: href(s.bucket, 'replace', { source: s.name }), 'aria-label': `Upload a new version of ${s.name}` }) : null}{' '}
    {button({ icon: 'trash-2', small: true, href: href(s.bucket, 'remove', { source: s.name }), title: `Remove ${s.name}` })}
  </>,
]
