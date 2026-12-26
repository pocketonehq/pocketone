import home from './_private/home'

export default {
  menu: [
    {
      heading: 'Logs',
      order: 10,
      tabs: [
        { label: 'Logs' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
