<% const ui = require('ui'); const { grants, kinds, path } = require('billing') -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% const add = ui.button({ label: 'New SKU', icon: 'plus', primary: true, href: '/_/billing/skus/new', 'data-panel': true }) -%>
<% if (!data.skus.length) { -%>
<%- ui.empty({ title: 'Nothing to sell yet.', text: 'A SKU is one thing you sell: what it gives the buyer, and its price.', icon: 'package' }, add) %>
<% } else { -%>
<% slot('actions', () => { %><%- add %><% if (data.shops.length) { %><%- ui.menu({ title: 'More' }, ...data.shops.map((s) => ui.button({ label: `All ${s.title} prices`, icon: 'tags', href: path('collections', s.collection) }))) %><% } %><% }) -%>
<%- ui.table({
  columns: ['SKU', 'Grants', 'Price', 'Status'],
  rows: data.skus.map((s) => [
    [ui.link(s.name || s.key, path('billing', 'skus', s.id), { 'data-panel': true }), ui.html('<span class="billing-more">'), s.name ? [ui.mono(s.key), ' '] : '', ui.muted(kinds[s.kind]), ui.html('</span>')],
    grants(s.grants),
    [ui.html('<div data-prices></div>'), ui.link('Check prices', path('billing', 'skus', s.id, 'prices'), { 'data-check': true, 'data-quiet': true, 'aria-label': 'Check prices of ' + s.key })],
    s.active ? ui.badge('On sale', 'ok') : ui.badge('Not on sale'),
  ]),
}) %>
<script src="<%= asset('/billing/prices.js') %>" defer></script>
<% } -%>
