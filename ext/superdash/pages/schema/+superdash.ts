import { locked } from '../_private/superdash'

export default {
  menu: (ctx) => [
    {
      heading: 'Database',
      order: 10,
      tabs: [
        { label: 'Overview', path: 'diagram' },
        ...(locked(ctx) ? [] : [{ label: 'Import and export', path: 'export' }]),
      ],
    },
  ],
} satisfies superdash.Options
