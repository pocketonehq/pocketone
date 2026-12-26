// Cron expressions in words, and when one is due next, read as PocketBase reads them (tools/cron). Times are UTC.

const macros: { [name: string]: string } = {
  '@yearly': '0 0 1 1 *', '@annually': '0 0 1 1 *', '@monthly': '0 0 1 * *', '@weekly': '0 0 * * 0', '@daily': '0 0 * * *', '@midnight': '0 0 * * *', '@hourly': '0 * * * *',
}
const limits = [[0, 59], [0, 23], [1, 31], [1, 12], [0, 6]]
const days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']

const segments = (expression: string) => (macros[expression] ?? expression).split(' ')

/** The minutes, hours, days, months and weekdays an expression is due in. */
const slots = (expression: string): number[][] => segments(expression).map((segment, i) => {
  const [min, max] = limits[i], out = new Set<number>()
  for (const part of segment.split(',')) {
    const [range, step = '1'] = part.split('/')
    const [from, to = from] = range === '*' ? [min, max] : range.split('-').map(Number)
    for (let n = from; n <= to; n += Number(step)) out.add(n)
  }
  return [...out].sort((a, b) => a - b)
})

/** The first minute after a moment that an expression is due in, or nothing within five years: there may never be one. */
export function next(expression: string, after = new Date()): Date | undefined {
  const [minutes, hours, dates, inMonths, weekdays] = slots(expression)
  const start = Date.UTC(after.getUTCFullYear(), after.getUTCMonth(), after.getUTCDate())
  for (let i = 0; i < 5 * 366; i++) {
    const day = new Date(start + i * 24 * 3600e3)
    if (!dates.includes(day.getUTCDate()) || !inMonths.includes(day.getUTCMonth() + 1) || !weekdays.includes(day.getUTCDay())) continue
    for (const h of hours) for (const m of minutes) {
      const at = new Date(+day + (h * 60 + m) * 60e3)
      if (at > after) return at
    }
  }
}

const and = (list: string[]) => (list.length < 2 ? list.join('') : list.slice(0, -1).join(', ') + ' and ' + list.at(-1))
const two = (n: number) => String(n).padStart(2, '0')
const nth = (n: number) => n + (n % 100 > 10 && n % 100 < 14 ? 'th' : ['th', 'st', 'nd', 'rd'][n % 10] ?? 'th')

/** An expression in words, such as "Every day at 03:17 UTC", or nothing for one that would take too many. */
export function words(expression: string): string {
  const [minute, hour, date, month, weekday] = segments(expression), all = slots(expression), [m, h, d, mo, w] = all
  if (!next(expression)) return ''
  const anyDay = date === '*' && month === '*' && weekday === '*'
  const every = (segment: string) => Number(/^\*\/(\d+)$/.exec(segment)?.[1] ?? 0)

  if (anyDay && hour === '*') {
    if (minute === '*') return 'Every minute'
    if (every(minute) > 1 && 60 % every(minute) === 0 && m.length > 1) return `Every ${every(minute)} minutes`
    if (m.length === 1) return m[0] ? `Every hour, ${m[0]} ${m[0] === 1 ? 'minute' : 'minutes'} past` : 'Every hour'
    return ''
  }
  if (m.length > 1 || h.length > 4 && !every(hour)) return ''
  if (anyDay && every(hour) > 1 && 24 % every(hour) === 0 && h.length > 1) return `Every ${every(hour)} hours${m[0] ? `, ${m[0]} ${m[0] === 1 ? 'minute' : 'minutes'} past` : ''}`
  if (h.length > 4) return ''
  const at = ` at ${and(h.map((n) => `${two(n)}:${two(m[0])}`))} UTC`
  if (anyDay) return 'Every day' + at
  if (date === '*' && month === '*') return (weekday === '1-5' ? 'Monday to Friday' : 'Every ' + and(w.map((n) => days[n]))) + at
  if (weekday !== '*' || d.length > 4) return ''
  if (month === '*') return `On the ${and(d.map(nth))} of every month` + at
  return mo.length === 1 ? `Every year on ${and(d.map((n) => `${n} ${months[mo[0] - 1]}`))}` + at : ''
}
