export default {
  menu: [
    {
      heading: 'Site',
      order: 10,
      tabs: [
        { label: 'Application' },
      ],
    },
    {
      heading: 'System',
      order: 10,
      tabs: [
        { label: 'Requests', path: 'requests' },
      ],
    },
  ],
} satisfies superdash.Options
