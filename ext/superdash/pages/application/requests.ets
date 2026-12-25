<%- include('stub', {
  about: 'Which requests the app accepts, and how many.',
  has: [
    'Rate limits',
    'Batch requests',
    'Proxies whose client IP the app trusts',
    'IP addresses superusers may use',
  ],
  now: '/_classic/#/settings',
}) %>
