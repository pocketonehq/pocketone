// How a bucket, source or document is doing, as buckets.ts says it. data-busy keeps live.js asking.
import type { State } from 'buckets'

export default ({ text, error, bad, busy }: State) => (
  <>
    <span class={bad ? 'wrong' : undefined} data-busy={busy}>{text}</span>
    {error ? <div class={bad ? 'wrong' : 'muted help'}>{error}</div> : null}
  </>
)
