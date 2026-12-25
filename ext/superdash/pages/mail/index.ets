<%- include('stub', {
  about: "Who the app's mail comes from, and the server that sends it.",
  has: [
    'Sender name and address',
    'SMTP server',
    'Send a test email',
  ],
  now: '/_classic/#/settings/mail',
}) %>
