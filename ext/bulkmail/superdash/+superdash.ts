import home from './_private/home'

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
      ],
    },
    {
      heading: 'Settings',
      group: 'Mail',
      order: 20,
      tabs: [
        { label: 'Bulk mail', path: 'settings' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
