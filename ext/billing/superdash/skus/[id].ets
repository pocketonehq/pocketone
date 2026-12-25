<% const ui = require('ui'); const { path } = require('billing'); const { sku } = data -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Delete', icon: 'trash-2', href: path('billing', 'skus', sku.id, 'delete') }) %><% }) -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('skuform') %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<h2>Prices</h2>
<article><div data-prices></div><a href="<%= path('billing', 'skus', sku.id, 'prices') %>" data-check>Check prices</a></article>
<% if (data.prices.length) { -%>
<%- ui.table({
  columns: ['Processor', { label: 'Its prices', end: true, unseen: true }],
  rows: data.prices.map((p) => {
    const at = path('collections', p.skuCollection), name = p.title || p.name
    return [name, [
      ui.button({ label: name + ' prices', small: true, href: `${at}?q=${encodeURIComponent(`sku = '${sku.key}'`)}` }), ' ',
      ui.button({ label: `Add a ${name} price`, icon: 'plus', small: true, href: at + '/new' }),
    ]]
  }),
}) %>
<% } -%>
<script src="<%= asset('/billing/prices.js') %>" defer></script>
