// The HTML of a mail template's preview.
import { refused } from 'api'
import { ext } from '../../_private/mail'
import { plain, show } from '../../_private/message'
import { about } from '../../_private/template'

export default {
  post(ctx) {
    let message
    try {
      message = ext(ctx, 'templates/preview', { template: ctx.params.id, about: about(ctx).about })
    } catch (e: any) {
      throw ctx.httpError(e.status, refused(e).problem)
    }
    return show(ctx, message.html || plain(message.text))
  },
} satisfies pages.Handlers
