// When a campaign sends, how often and how fast.
import { every, repeats } from '../../_private/bits'
import { isDraft, left, tab } from '../../_private/campaign'
import { reach } from '../../_private/mail'

// A date as its input has it, to the minute, and back. One left as it was keeps its seconds.
const shown = (d: string) => d.replace(' ', 'T').slice(0, 16)
const sent = (typed: string, was: string) => (typed === shown(was) ? was : typed && typed.replace('T', ' ') + ':00.000Z')
const time = 'datetime-local' as any

export default tab('schedule', {
  values: (c) => ({ scheduled_at: shown(c.scheduled_at), repeat_days: String(c.repeat_days), repeat_until: shown(c.repeat_until), rate_per_sec: c.rate_per_sec || '' }),
  fields: (_, c) => [
    { key: 'scheduled_at', label: 'Send at (UTC)', type: time, help: 'Leave it empty to send it right away.' },
    { key: 'repeat_days', label: 'Repeat', type: 'select', options: repeats.some((r) => r.value === String(c.repeat_days)) ? repeats : [...repeats, { value: String(c.repeat_days), label: every(c.repeat_days) }] },
    { key: 'repeat_until', label: 'Repeat until (UTC)', type: time, help: 'Each time, it goes to everyone who matches the audience then. Leave this empty to repeat until you cancel the campaign.' },
    { key: 'rate_per_sec', label: 'Most messages a second', type: 'number', min: 0, help: "Leave it empty for the app's limit. A campaign can only be slower." },
  ],
  load(ctx, c) {
    if (!isDraft(c)) return {}
    const r = reach(ctx, c.id)
    return { r, left: left(ctx, c, r) }
  },
  body(_, typed, errors, c) {
    const at = sent(typed.scheduled_at, c.scheduled_at), days = Number(typed.repeat_days)
    if (c.status === 'scheduled' && at !== c.scheduled_at && !(new Date(at.replace(' ', 'T')) > new Date())) {
      errors.scheduled_at = 'That would send it now. To send it now, pause it, save this again and press Resume, which asks first.'
    }
    return { scheduled_at: at, repeat_days: days, repeat_until: days ? sent(typed.repeat_until, c.repeat_until) : '', rate_per_sec: typed.rate_per_sec || 0 }
  },
})
