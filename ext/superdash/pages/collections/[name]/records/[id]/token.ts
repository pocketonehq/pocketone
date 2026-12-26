// Makes a token that signs in as an account, for testing or support.
import { languages } from '../../../../api-preview/_private/calls'
import { cameFrom, collection, crumbs, label, record, recordHref, refusal, withBack } from '../../../_private/records'

// The token is typed in by hand, so a copied example isn't a password to the account.
const examples = (url: string) => [`import PocketBase from 'pocketbase';

const pb = new PocketBase('${url}');

const token = '...';
pb.authStore.save(token, null);`, `import 'package:pocketbase/pocketbase.dart';

final pb = PocketBase('${url}');

final token = '...';
pb.authStore.save(token, null);`].map((text, i) => ({ ...languages[i], text }))

export default {
  load(ctx) {
    const c = collection(ctx)
    if (!c.auth) throw ctx.httpError(404)
    const rec = record(ctx, c)
    const name = label(c, rec), back = cameFrom(ctx, c), about = withBack(recordHref(c, rec.id), c, back)
    ctx.meta('title', 'Sign-in token')
    return { parents: crumbs([c.name, back], [name, about]), c, rec, name, about, minutes: '60' }
  },
  post(ctx) {
    const { c, rec } = ctx.data
    const minutes = ctx.req.event.request.postFormValue('minutes')
    const duration = Math.round(Number(minutes) * 60)
    if (!(duration >= 1)) {
      ctx.res.status(400)
      return { minutes, problem: 'Enter how many minutes the token should last.' }
    }
    try {
      const url = `/api/collections/${encodeURIComponent(c.name)}/impersonate/${encodeURIComponent(rec.id)}`
      // 127.0.0.1 as in the API preview
      return { minutes, examples: examples(ctx.req.url.origin.replace('//localhost', '//127.0.0.1')), token: ctx.pb().send(url, { method: 'POST', body: { duration } }).token }
    } catch (e) {
      ctx.res.status(400)
      return { minutes, problem: refusal(e).message }
    }
  },
} satisfies pages.Handlers
