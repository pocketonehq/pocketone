<% const { path } = require('billing'); const { sku } = data -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button> <a class="button" href="<%= path('billing', 'skus', sku.id, 'delete') %>">Delete</a></div>
</form>
<h2>Prices</h2>
<div><div data-prices></div><a href="<%= path('billing', 'skus', sku.id, 'prices') %>" data-check>Check prices</a></div>
<% if (data.prices.length) { -%>
<p class="bar"><% for (const p of data.prices) { const at = path('collections', p.skuCollection), name = p.title || p.name -%>
<a class="button" href="<%= at %>?q=<%= encodeURIComponent(`sku = '${sku.key}'`) %>"><%= name %> prices</a> <a class="button" href="<%= at %>/new">Add a <%= name %> price</a>
<% } %></p>
<% } -%>
<script src="<%= asset('/billing/prices.js') %>" defer></script>
