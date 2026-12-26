// The two ways to look at every collection at once: the diagram, and the API rules in a table.
// Both show the system collections or leave them out.
export const system = (ctx: pages.Context): string => (ctx.req.query('system') ? '1' : '')
export function views(ctx: pages.Context, current: 'diagram' | 'diagram/rules') {
  const query = system(ctx) && '?system=1'
  return [
    { label: 'Fields and relations', icon: 'workflow', href: '/_/schema/diagram' + query, current: current === 'diagram' },
    { label: 'Rules', icon: 'shield-check', href: '/_/schema/diagram/rules' + query, current: current === 'diagram/rules' },
  ]
}

/** The two halves of Import and export. */
export const transfer = (current: 'export' | 'import') => [
  { label: 'Export', icon: 'download', href: '/_/schema/export', current: current === 'export' },
  { label: 'Import', icon: 'upload', href: '/_/schema/export/import', current: current === 'import' },
]
