import home from './_private/home'

export default {
  menu: [
    {
      heading: 'Backups',
      order: 10,
      tabs: [
        { label: 'Backups' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
