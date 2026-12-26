import { locked } from '../_private/superdash'

export default {
  menu: (ctx) => [
    {
      heading: 'Database',
      order: 10,
      tabs: [
        { label: 'Overview', path: 'diagram' },
        ...(locked(ctx) ? [] : [{ label: 'Export', path: 'export' }, { label: 'Import', path: 'import' }]),
      ],
    },
  ],
} satisfies superdash.Options
