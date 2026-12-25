<% const { num } = require('api'), ui = require('ui'); const { checkout, processors } = data.procs -%>
<% if (!processors.length) { -%>
<%- ui.notice('warn', "No payment processor is installed. Manual grants work. To sell, add a processor extension (Stripe, Paddle, Creem) to this app's build.") %>
<% } -%>
<%- ui.stats(...data.totals.map((t) => ui.stat(ui.link(t.label, '/_/billing/customers?status=' + t.status), num(t.n)))) %>
<% if (processors.length) { -%>
<%- ui.heading('Payment processors', ui.button({ label: 'Settings', icon: 'settings', href: '/_/billing/settings' })) %>
<%- ui.list(processors.map((p) => [ui.html(`<strong>${ui.escape(p.title || p.name)}</strong>`), [
  p.configured ? ui.badge('Ready', 'ok') : ui.badge('not set up', 'bad'),
  p.name === checkout ? [' ', ui.badge('takes checkouts', 'info')] : '',
  p.sandbox ? [' ', ui.badge('test mode', 'warn')] : '',
]])) %>
<% } -%>
<h2>Latest changes</h2>
<%- include('items', { rows: data.items }) %>
<h2>Webhook errors</h2>
<%- include('events', { rows: data.events, none: 'None lately.' }) %>
