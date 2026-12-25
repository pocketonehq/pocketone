<% const { grants, path } = require('billing') -%>
<p class="bar"><a class="button primary" href="/_/billing/skus/new">New SKU</a>
<% for (const p of data.prices) { %><a class="button" href="<%= path('collections', p.skuCollection) %>"><%= p.title || p.name %> prices</a>
<% } %></p>
<% if (!data.skus.length) { -%>
<p class="muted">No SKUs yet. Add one with what it grants, then its price at each processor.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">SKU</th><th scope="col">Name</th><th scope="col">Kind</th><th scope="col">Grants</th><th scope="col">Prices</th><th scope="col">On sale</th></tr></thead>
<tbody>
<% for (const s of data.skus) { -%>
<tr><td><a href="<%= path('billing', 'skus', s.id) %>"><%= s.key %></a></td><td><%= s.name %></td><td><%= s.kind %></td><td><%= grants(s.grants) %></td>
<td><div data-prices></div><a href="<%= path('billing', 'skus', s.id, 'prices') %>" data-check aria-label="Check prices of <%= s.key %>">Check prices</a></td>
<td><%= s.active ? 'yes' : 'no' %></td></tr>
<% } -%>
</tbody></table></div>
<script src="<%= asset('/billing/prices.js') %>" defer></script>
<% } -%>
