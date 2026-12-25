// A passage a search found. n is its number in an answer, score how well it matched.
import { documentHref, href, recordHref } from 'buckets'

type Props = { bucket: string; source?: string; name: string; label?: string; heading?: string; lines?: [number, number]; record?: any; text: string; n?: number; score?: number }

export default ({ bucket, source, name, label = name, heading, lines, record, text, n, score }: Props) => (
  <article class="passage">
    <div class="bar">
      {n ? <strong>[{n}]</strong> : null}
      <a class="muted" href={href(bucket)}>{bucket}</a>
      {source && source !== name ? <span class="muted">{source} ›</span> : null}
      {record ? <a href={recordHref(record)}><strong>{label}</strong></a>
        : source ? <a href={documentHref({ bucket, source, name })}><strong>{label}</strong></a> : <strong>{label}</strong>}
      {heading ? <span class="muted">› {heading}</span> : null}
      {lines ? <span class="muted">{lines[0] === lines[1] ? `line ${lines[0]}` : `lines ${lines[0]} to ${lines[1]}`}</span> : null}
      {score === undefined ? null : <span class="muted score" title="Higher is better">{score.toFixed(4)}</span>}
    </div>
    <pre>{text}</pre>
  </article>
)
