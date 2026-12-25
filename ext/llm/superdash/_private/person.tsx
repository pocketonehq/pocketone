// Whom a call was for. names is from people() in usage.ts.
import { userOf } from './usage'

export default ({ subject, names }: { subject: string; names: { [subject: string]: string } }) => {
  const user = userOf(subject)
  if (user) {
    return names[subject]
      ? <a href={`/_/collections/${encodeURIComponent(user.collection)}/records/${encodeURIComponent(user.id)}`} title={subject}>{names[subject]}</a>
      : <span title={subject}>{user.id}</span>
  }
  if (!subject) return <span class="muted" title="Calls made with plain $llm">The app itself</span>
  if (subject.startsWith('guest:ip:')) return <>Guest at {subject.slice(9)}</>
  if (subject.startsWith('guest:')) return <span title={subject}>Guest {subject.slice(6, 14)}</span>
  return <>{subject}</> // a name an onCall handler gave it
}
