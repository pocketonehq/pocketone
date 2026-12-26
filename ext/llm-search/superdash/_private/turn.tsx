// A question and its answer, with the passages it came from.
import { count } from 'api'
import { cost } from 'buckets'
import markdown from 'markdown'
import Passage from 'passage'
import { card, details, notice } from 'ui'
import type { Turn } from 'conversation'

export default ({ question, answer, error, passages, costMicroUSD }: Turn) =>
  card(
    question,
    error ? notice('bad', error) : <div class="search-answer" dangerouslySetInnerHTML={{ __html: markdown(answer) }} />,
    passages.length
      ? details(
          `From ${count(passages.length, 'passage')}${costMicroUSD ? `, ${cost(costMicroUSD)}` : ''}`,
          passages.map((p, i) => <Passage n={i + 1} bucket={p.index} name={p.id} label={p.title || p.id} heading={p.heading} record={p.record} text={p.text} />),
        )
      : null,
  )
