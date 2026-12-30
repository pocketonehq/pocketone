import { refused } from 'api'
import { home, parents } from './_private/backups'

export const load = (ctx: pages.Context) => {
  ctx.meta('title', 'Upload a backup')
  return { parents, error: '' }
}

// backups.js sends the file in parts instead (parts.go). This is for a browser without JavaScript.
export const post = async (ctx: pages.Context) => {
  // Reads the form outside the VM: a large file can take minutes. What's over 32 MB goes to a temporary file, and from
  // there to the API; none of it is ever in JS.
  await ctx.req.event.request.parseMultipartForm.async(32 << 20)
  try {
    ctx.pb().backups.upload({ file: ctx.req.files('file') })
  } catch (e) {
    const { problem, errors } = refused(e)
    ctx.res.status(400)
    return { problem, error: errors.file }
  }
  return ctx.res.redirect(home, { status: 303, flash: 'Uploaded the backup.' })
}
