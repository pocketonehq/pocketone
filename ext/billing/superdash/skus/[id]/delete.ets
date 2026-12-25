<% const { count } = require('api'); const { grants } = require('billing'); const { sku, having } = data -%>
<%- include('problem') %>
<p>Delete the SKU <strong><%= sku.key %></strong>? It can't be bought any more, and this can't be undone.</p>
<% if (having) { -%>
<p class="err"><%= count(having, "item that hasn't ended has", "items that haven't ended have") %> this SKU.<% if (grants(sku.grants)) { %> Whoever has one stops getting what it grants (<%= grants(sku.grants) %> for each unit).<% } %> Subscriptions aren't cancelled, so they're still charged.</p>
<% } -%>
<p>To stop selling it and leave buyers alone, turn off <strong>On sale</strong> instead.<% if (data.prices) { %> Its prices at the processors aren't deleted with it.<% } %></p>
<form method="post" class="bar"><button class="danger">Delete SKU</button> <a class="button" href="<%= data.back %>">Cancel</a></form>
