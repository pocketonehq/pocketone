export default {
  menu: [
    {
      heading: 'Mail',
      order: 10,
      tabs: [
        { label: 'Campaigns' },
        { label: 'Templates', path: 'templates' },
        { label: 'Topics', path: 'topics' },
        { label: 'Suppressions', path: 'suppressions' },
        { label: 'Bulk mail settings', path: 'settings' },
      ],
    },
  ],
} satisfies superdash.Options
