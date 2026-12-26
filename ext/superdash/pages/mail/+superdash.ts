import home from './_private/home'

export default {
  menu: [
    {
      heading: 'Settings',
      group: 'Mail',
      order: 10,
      tabs: [
        { label: 'Sender and server' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
