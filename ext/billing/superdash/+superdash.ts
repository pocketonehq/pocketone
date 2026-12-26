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
        { label: 'Settings', path: 'settings' },
      ],
    },
  ],
} satisfies superdash.Options
