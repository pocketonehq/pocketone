// The HTML of a campaign's preview.
import { refused } from 'api'
import { op } from '../../_private/mail'
import { plain, show } from '../../_private/message'

export default {
  get(ctx) {
    let message
    try {
      message = op(ctx, 'preview', { campaign: ctx.params.id })
    } catch (e: any) {
      throw ctx.httpError(e.status, refused(e).problem)
    }
    return show(ctx, message.html || plain(message.text))
  },
} satisfies pages.Handlers
