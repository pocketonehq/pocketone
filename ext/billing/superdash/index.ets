<% const { cut, num } = require('api'), ui = require('ui'); const { attention, latest, steps, totals } = data -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% const next = steps.find((s) => !s.done) -%>
<% if (next && latest.length) { if (next.href) { -%>
<%- ui.notice('info', 'New customers can\'t check out yet. Next: ', ui.link(next.title.toLowerCase(), next.href, { 'data-panel': next.panel }), '.') %>
<% } -%>
<% } else if (next) { -%>
<%- ui.lead('Sell subscriptions and one-time purchases from your app. This is what it needs first.') %>
<ol class="billing-steps">
<% steps.forEach((s, i) => { -%>
<li<% if (s === next) { %> aria-current="step"<% } else if (s.done) { %> class="finished"<% } %>><span class="mark"><% if (s.done) { %><%- ui.icon('check', 'Done') %><% } else { %><%= i + 1 %><% } %></span>
<div class="text"><strong><%= s.title %></strong><% if (!s.done) { %><p><%= s.text %></p><% } %></div>
<% if (!s.done && s.href) { %><%- ui.button({ label: s.label, href: s.href, primary: s === next, 'data-panel': s.panel }) %><% } %></li>
<% }) -%>
</ol>
<% } -%>
<% if (totals.length) { %><%- ui.stats(...totals.map((t) => ui.stat(ui.link(t.label, t.href), num(t.n)))) %><% } -%>
<% if (attention.length) { -%>
<h2>Needs attention</h2>
<%- ui.table({
  columns: ['What', 'Why', { label: 'How many', numeric: true }],
  rows: attention.map((a) => [ui.link(a.label, a.href), cut(a.text), num(a.n)]),
}) %>
<% } -%>
<% if (latest.length) { -%>
<h2>Latest changes</h2>
<%- include('items', { ctx, rows: latest, names: data.names }) %>
<% } else if (!next) { -%>
<%- ui.empty({ title: 'Nobody has bought anything yet.', text: "Everything is set up. Your app starts a checkout with a SKU's key.", icon: 'credit-card' }, ui.button({ label: 'How to add a checkout', icon: 'book-open', href: 'https://pocketone.dev/docs/billing/checkout', target: '_blank', rel: 'noopener' })) %>
<% } -%>
