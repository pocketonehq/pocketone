import home from './_private/home'

export default {
  menu: [
    {
      heading: 'AI',
      order: 10,
      tabs: [
        { label: 'Usage' },
      ],
    },
    {
      heading: 'Settings',
      group: 'AI',
      order: 10,
      tabs: [
        { label: 'Providers', path: 'providers' },
        { label: 'Models', path: 'models' },
        { label: 'Limits', path: 'limits' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
