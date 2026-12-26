import home from './_private/home'

export default {
  menu: [
    {
      heading: 'Settings',
      group: 'App',
      order: 10,
      tabs: [
        { label: 'General' },
      ],
    },
    {
      heading: 'Settings',
      group: 'Server',
      order: 10,
      tabs: [
        { label: 'Requests', path: 'requests' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
