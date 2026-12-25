// A source in its bucket's table.
import { count, size } from 'api'
import { about, href, reads, refreshes, replaceable, sourceState } from 'buckets'
import State from 'state'

export default ({ s, model, page }: { s: any; model: string; page: number }) => (
  <tr>
    <td>
      <a href={href(s.bucket, 'documents', { source: s.name })}>{s.name}</a>
      <div class="muted help">{about(s)}{reads(s).map((r) => <> · <span title={r.at}>{r.text}</span></>)}</div>
    </td>
    <td class="line">{count(s.documents, 'document')}</td>
    <td class="line">{size(s.bytes)}</td>
    <td><State {...sourceState(s, model)} /></td>
    <td>
      <div class="acts">
        {refreshes[s.kind] ? (
          <form method="post" action={href(s.bucket, 'refresh')}>
            <input type="hidden" name="source" value={s.name} />
            <input type="hidden" name="page" value={page} />
            <button title={refreshes[s.kind]} aria-label={`Refresh ${s.name}`} disabled={s.status === 'reading'}>Refresh</button>
          </form>
        ) : null}
        {replaceable(s) ? <a class="button" href={href(s.bucket, 'replace', { source: s.name })} aria-label={`Upload a new version of ${s.name}`}>New version</a> : null}
        <a class="button" href={href(s.bucket, 'remove', { source: s.name })} aria-label={`Remove ${s.name}`}>Remove</a>
      </div>
    </td>
  </tr>
)
