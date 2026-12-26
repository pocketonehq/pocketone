// The HTML of a mail template's preview.
import { refused } from 'api'
import { ext } from '../../_private/mail'
import { plain, show } from '../../_private/message'
import { about } from '../../_private/template'

const get = (ctx: pages.Context) => {
  let message
  try {
    message = ext(ctx, 'templates/preview', { template: ctx.params.id, about: about(ctx).about })
  } catch (e: any) {
    throw ctx.httpError(e.status, refused(e).problem)
  }
  return show(ctx, message.html || plain(message.text))
}

export default { get, post: get } satisfies pages.Handlers
