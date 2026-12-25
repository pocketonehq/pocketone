// The session is an auth token in a cookie (setSession in superdash.go). A new password or email, and signing out
// everywhere, end every token of the account.

/** Gives the signed-in account's browser a new token, after a change that ended the one it had. */
export function staySignedIn(ctx: pages.Context) {
  const me = ctx.app.findRecordById(ctx.auth!.collection().name, ctx.auth!.id)
  ctx.res.cookie('pb_superdash', me.newAuthToken(), { path: '/_/', maxAge: me.collection().authToken.duration })
}

export const isMe = (ctx: pages.Context, c: { name: string }, id: string) => ctx.auth!.collection().name === c.name && ctx.auth!.id === id
