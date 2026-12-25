// The two pages of the overview. Both show the system collections or leave them out.
export const system = (ctx: pages.Context): string => (ctx.req.query('system') ? '1' : '')
export const tabs = (ctx: pages.Context, current: string) =>
  [['Fields and relations', '/_/schema/diagram'], ['Rules', '/_/schema/diagram/rules']].map(([label, href]) =>
    ({ label, href: href + (system(ctx) && '?system=1'), current: label === current }))
