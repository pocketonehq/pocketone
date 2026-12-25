// Everyone who can do everything in the app.
import { accounts } from './_private/superusers'

export const load = (ctx: pages.Context) => ({ superusers: accounts(ctx).getFullList({ sort: 'email' }) })
