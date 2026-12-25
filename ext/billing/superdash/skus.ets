<% const ui = require('ui'); const { grants, path } = require('billing') -%>
<% const prices = data.prices.map((p) => ui.button({ label: (p.title || p.name) + ' prices', href: path('collections', p.skuCollection) })) -%>
<% slot('actions', () => { %><%- prices.length > 1 ? ui.menu({ label: 'Prices', icon: 'tags' }, ...prices) : prices %><%- ui.button({ label: 'New SKU', icon: 'plus', primary: true, href: '/_/billing/skus/new' }) %><% }) -%>
<%- ui.table({
  columns: ['SKU', 'Name', 'Kind', 'Grants', 'Prices', 'On sale'],
  rows: data.skus.map((s) => [
    ui.link(s.key, path('billing', 'skus', s.id)),
    s.name,
    s.kind,
    grants(s.grants),
    [ui.html('<div data-prices></div>'), ui.link('Check prices', path('billing', 'skus', s.id, 'prices'), { 'data-check': true, 'aria-label': 'Check prices of ' + s.key })],
    s.active ? ui.badge('yes', 'ok') : ui.badge('no'),
  ]),
  empty: ui.empty({ title: 'No SKUs yet.', text: 'Add one with what it grants, then its price at each processor.', icon: 'package' }, ui.button({ label: 'New SKU', icon: 'plus', href: '/_/billing/skus/new' })),
}) %>
<% if (data.skus.length) { %><script src="<%= asset('/billing/prices.js') %>" defer></script><% } -%>
