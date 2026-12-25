// How a bucket, source or document is doing, as buckets.ts says it: a badge, and what went wrong under it. data-busy
// keeps live.js asking.
import { badge } from 'ui'
import type { State } from 'buckets'

export default ({ text, error, bad, busy, tone }: State) => (
  <>
    <span data-busy={busy}>{badge(text, bad ? 'bad' : tone ?? (busy ? 'info' : undefined))}</span>
    {error ? <><br /><small>{error}</small></> : null}
  </>
)
