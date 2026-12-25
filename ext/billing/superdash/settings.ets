<% const ui = require('ui'); const { checkout, processors } = data.procs -%>
<h2>Payment processors</h2>
<%- ui.table({
  columns: ['Processor', 'Status', 'Setup'],
  rows: processors.map((p) => [
    ui.html(`<strong>${ui.escape(p.title || p.name)}</strong>`),
    [
      p.configured ? ui.badge('Ready', 'ok') : ui.badge('Needs keys', 'bad'),
      p.sandbox ? [' ', ui.badge('test mode', 'warn')] : '',
      p.name === checkout ? [' ', ui.badge('takes checkouts', 'info')] : '',
      p.merchantOfRecord ? [' ', ui.badge('merchant of record')] : '',
    ],
    p.setupUrl ? ui.button({ label: p.configured ? 'Settings' : 'Set up', icon: 'settings', small: true, href: p.setupUrl }) : ['Webhook URL: ', ui.copy(p.webhookUrl)],
  ]),
  empty: ui.empty({ title: 'None installed.', text: "Add a processor extension (Stripe, Paddle, Creem) to this app's build.", icon: 'credit-card' }),
}) %>
<%- ui.heading('Reconcile', ui.button({ label: 'Reconcile', icon: 'refresh-cw', href: '/_/billing/settings/reconcile' })) %>
<p>Read every item that hasn't ended from its processor again and fix what's different.</p>
<h2>Settings</h2>
<% if (data.settings) { %><%- include('settings') %><% } else { %><p><small>Settings need the Settings extension (ext/settings).</small></p><% } -%>
