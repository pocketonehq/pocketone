// A passage a search found. n is its number in an answer, score how well it matched.
import { documentHref, href, recordHref } from 'buckets'
import { link, muted, spacer, toolbar } from 'ui'

type Props = { bucket: string; source?: string; name: string; label?: string; heading?: string; lines?: [number, number]; record?: any; text: string; n?: number; score?: number }

export default ({ bucket, source, name, label = name, heading, lines, record, text, n, score }: Props) => (
  <article class="search-passage">
    {toolbar(
      n ? <strong>[{n}]</strong> : null,
      muted(link(bucket, href(bucket))),
      source && source !== name ? muted(source, ' ›') : null,
      record ? link(<strong>{label}</strong>, recordHref(record))
        : source ? link(<strong>{label}</strong>, documentHref({ bucket, source, name })) : <strong>{label}</strong>,
      heading ? muted('› ', heading) : null,
      lines ? muted(lines[0] === lines[1] ? `line ${lines[0]}` : `lines ${lines[0]} to ${lines[1]}`) : null,
      score === undefined ? null : <>{spacer}<small title="Higher is better">{score.toFixed(4)}</small></>,
    )}
    <pre>{text}</pre>
  </article>
)
