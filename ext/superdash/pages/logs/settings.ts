import type { Input } from 'inputs'
import settings, { save } from 'appsettings'
import { parents } from './_private/logs'

const fields: Input[] = [
  { key: 'logs.maxDays', label: 'Days to keep logs', type: 'number', min: 0, required: true, help: '0 deletes all logs and stops keeping them.' },
  { key: 'logs.minLevel', label: 'Lowest level to log', type: 'number', min: -100, max: 100, required: true, help: 'Anything below it is ignored. The default levels are -4 DEBUG, 0 INFO, 4 WARN and 8 ERROR.' },
  { key: 'logs.maxDataSize', label: 'Largest data of an entry, in bytes', type: 'number', min: 0, help: "0 is the default, about 16 KB. Larger data is cut, so some of an entry's data can be missing." },
  { key: 'logs.logIP', label: 'Log IP addresses', type: 'bool' },
  { key: 'logs.logAuthId', label: 'Log the id of the signed-in account', type: 'bool' },
]
const page = settings(fields)

export default {
  load(ctx) {
    ctx.meta('title', 'Log settings')
    return { ...page.load!(ctx), parents }
  },
  post: (ctx) => save(ctx, fields, ctx.data.values) ?? ctx.res.redirect('/_/logs/', { status: 303, flash: 'Saved the log settings.' }),
} satisfies pages.Handlers
