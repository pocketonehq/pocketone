import home from './_private/home'

export default {
  menu: [
    {
      heading: 'Billing',
      order: 10,
      tabs: [
        { label: 'Overview' },
        { label: 'Customers', path: 'customers' },
        { label: 'SKUs', path: 'skus' },
        { label: 'Events', path: 'events' },
      ],
    },
    {
      heading: 'Settings',
      group: 'Billing',
      order: 10,
      tabs: [
        { label: 'Checkout', path: 'settings' },
      ],
    },
  ],
  home,
} satisfies superdash.Options
