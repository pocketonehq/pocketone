<% const ui = require('ui'); const { money, title } = require('billing') -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<div data-prices>
<% if (data.failed) { %><div><%- ui.badge('Error', 'bad') %> <%= data.failed %></div><% } else if (!data.prices.length) { %><div><small>No price yet, so it can't be bought.</small></div><% } -%>
<% if (data.prices.length && !data.prices.some((p) => p.sells)) { %><div><small>No price for new checkouts, so it can't be bought.</small></div><% } -%>
<% for (const p of data.prices) { -%>
<div<% if (p.ok && !p.sells) { %> class="billing-old"<% } %>><% if (p.ok) { %><%- ui.badge(p.amount ? money(p.amount, p.currency) : p.name, 'ok') %><% } else { %><%- ui.badge('Wrong', 'bad') %> <%= p.message %><% } %>
<small><%= title(ctx, p.processor) %><% if (p.price && !p.sells) { %>, renewals only<% } %></small>
<% if (p.price) { %><code><%= p.price %></code><% } if (p.ok && p.amount) { %> <small class="billing-name"><%= p.name %></small><% } %></div>
<% } -%>
</div>
