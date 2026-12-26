<% const ui = require('ui'); const { path } = require('billing'); const { sku, shops } = data -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% slot('actions', () => { %><%- ui.menu({ title: 'More' }, ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: path('billing', 'skus', sku.id, 'delete') })) %><% }) -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('skuform') %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<% // a processor whose collection isn't the usual one has its prices added there
const own = (s) => path('collections', s.collection) + '?q=' + encodeURIComponent(`sku = '${sku.key}'`)
const others = shops.flatMap((s) => [
  ...(s.field ? [] : [ui.button({ label: `Add a ${s.title} price`, icon: 'plus', href: path('collections', s.collection, 'new') })]),
  ui.button({ label: `Edit its ${s.title} prices`, icon: 'pencil', href: own(s) }),
]) -%>
<%- ui.heading('Prices',
  shops.some((s) => s.field) ? ui.button({ label: 'Add a price', icon: 'plus', href: path('billing', 'skus', sku.id, 'price') }) : '',
  others.length ? ui.menu({ title: 'More about prices' }, ...others) : '') %>
<article><div data-prices></div><a href="<%= path('billing', 'skus', sku.id, 'prices') %>" data-check data-quiet>Check prices</a></article>
<script src="<%= asset('/billing/prices.js') %>" defer></script>
