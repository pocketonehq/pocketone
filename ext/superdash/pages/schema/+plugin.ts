export default {
  menu: [
    {
      heading: 'Database',
      order: 10,
      tabs: [
        { label: 'Diagram', path: 'diagram' },
        { label: 'Export', path: 'export' },
        { label: 'Import', path: 'import' },
      ],
    },
  ],
} satisfies superdash.Plugin
