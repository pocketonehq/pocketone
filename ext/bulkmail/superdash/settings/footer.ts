// The footer as typed, before it's saved: its HTML, then its text version.
import { ext } from '../_private/mail'
import { plain, show } from '../_private/message'

export default {
  post(ctx) {
    const sent = ctx.req.event.request
    const { html, text, error } = ext(ctx, 'preview-footer', { footer: sent.postFormValue('footer'), postalAddress: sent.postFormValue('postalAddress') })
    return show(ctx, (error ? plain("This can't be saved: " + error) + '<hr>' : '') + html + '<hr>' + plain(text.trim()))
  },
} satisfies pages.Handlers
