import { save, values } from 'appsettings'
import { print, refused } from 'api'
import { read, type Input } from 'inputs'

const showIf = 's3.enabled'
const fields: Input[] = [
  { key: 's3.enabled', label: 'Keep files in S3 storage', type: 'bool' },
  { key: 's3.endpoint', label: 'Endpoint', type: 'text', placeholder: 'https://s3.us-east-1.amazonaws.com', required: true, showIf },
  { key: 's3.bucket', label: 'Bucket', type: 'text', required: true, showIf },
  { key: 's3.region', label: 'Region', type: 'text', required: true, showIf },
  { key: 's3.accessKey', label: 'Access key', type: 'text', required: true, showIf },
  { key: 's3.secret', label: 'Secret', type: 'secret', required: true, showIf },
  { key: 's3.forcePathStyle', label: 'Put the bucket in the path', type: 'bool', showIf, help: 'Addresses look like https://s3.amazonaws.com/BUCKET/KEY instead of https://BUCKET.s3.amazonaws.com/KEY. Some S3-compatible services need this.' },
]

export default {
  load(ctx) {
    const now = values(ctx, fields)
    return { fields, values: now, was: print(now), errors: {}, inS3: now['s3.enabled'] }
  },
  post(ctx) {
    const saved = ctx.data.values, sent = ctx.req.event.request
    if (sent.postFormValue('action') !== 'test') return save(ctx, fields, saved) ?? ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
    const { values: typed } = read(ctx, fields, saved)
    const again = (ok: boolean, message: string) => ({ values: { ...typed, 's3.secret': '' }, was: sent.postFormValue('was'), result: { ok, message } })
    if (print(typed) !== print(saved)) return again(false, 'Save your changes first. The test uses the saved settings.')
    try {
      ctx.pb().settings.testS3('storage')
    } catch (e) {
      return again(false, refused(e).problem)
    }
    return again(true, 'Connected. A test file was uploaded and deleted.')
  },
} satisfies pages.Handlers
