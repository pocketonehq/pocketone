// A question and its answer, with the passages it came from.
import { count } from 'api'
import { cost } from 'buckets'
import markdown from 'markdown'
import Passage from 'passage'
import type { Turn } from 'conversation'

export default ({ question, answer, error, passages, costMicroUSD }: Turn) => (
  <section class="turn">
    <p class="asked"><strong>{question}</strong></p>
    {error ? <p class="err" role="alert">{error}</p> : <div class="answer" dangerouslySetInnerHTML={{ __html: markdown(answer) }} />}
    {passages.length ? (
      <details>
        <summary>From {count(passages.length, 'passage')}{costMicroUSD ? `, ${cost(costMicroUSD)}` : ''}</summary>
        {passages.map((p, i) => <Passage n={i + 1} bucket={p.index} name={p.id} label={p.title || p.id} heading={p.heading} record={p.record} text={p.text} />)}
      </details>
    ) : null}
  </section>
)
