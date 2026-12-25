// When backups are made by themselves, and where all of them are kept: PocketBase's backups settings.
import type { Input } from 'inputs'
import { print, refused } from 'api'
import { save, values } from 'appsettings'
import { parents, typed } from './_private/backups'

const schedule: Input[] = [
  { key: 'backups.cron', label: 'Schedule', type: 'text', placeholder: 'Off', help: 'A cron expression, in UTC unless the app sets another time zone. Lists, steps, ranges and @yearly, @annually, @monthly, @weekly, @daily, @midnight and @hourly work too. Empty: no automatic backups.' },
]
const rest: Input[] = [
  { key: 'backups.cronMaxKeep', label: 'Automatic backups to keep', type: 'number', help: 'When there are more, the oldest automatic ones are deleted. Backups you make or upload stay.' },
  { key: 's3', label: 'Storage', type: 'heading', help: "Without S3, backups are kept in the app's data folder." },
  { key: 'backups.s3.enabled', label: 'Keep backups in S3 storage', type: 'bool' },
  ...([
    { key: 'backups.s3.endpoint', label: 'Endpoint', type: 'text' },
    { key: 'backups.s3.bucket', label: 'Bucket', type: 'text' },
    { key: 'backups.s3.region', label: 'Region', type: 'text' },
    { key: 'backups.s3.accessKey', label: 'Access key', type: 'text' },
    { key: 'backups.s3.secret', label: 'Secret', type: 'secret', onRemove: 'Backups in S3 stop working.' },
    { key: 'backups.s3.forcePathStyle', label: 'Force path-style addressing', type: 'bool', help: 'https://s3.example.com/BUCKET/KEY instead of https://BUCKET.s3.example.com/KEY.' },
  ] as Input[]).map((f) => ({ ...f, showIf: 'backups.s3.enabled' })),
]
const fields = [...schedule, ...rest]

const presets = [
  { cron: '0 0 * * *', label: 'Every day at 00:00' },
  { cron: '0 0 * * 0', label: 'Every Sunday at 00:00' },
  { cron: '0 0 * * 1,3', label: 'Every Monday and Wednesday at 00:00' },
  { cron: '0 0 1 * *', label: 'The first day of every month at 00:00' },
]

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Schedule and storage')
  const now = values(ctx, fields)
  return { parents, schedule, rest, presets, values: now, was: print(now), errors: {}, testable: now['backups.s3.enabled'] }
}

export const post = (ctx: pages.Context) => {
  if (typed(ctx, 'action') !== 'test') return save(ctx, fields, ctx.data.values) ?? ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
  try {
    ctx.pb().settings.testS3('backups')
    return { result: { ok: true } }
  } catch (e) {
    return { result: { ok: false, message: refused(e).problem } }
  }
}
