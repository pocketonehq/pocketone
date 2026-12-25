<% const ui = require('ui'); const { money, title } = require('billing') -%>
<div data-prices>
<% if (data.failed) { %><div><%- ui.badge('Error', 'bad') %> <%= data.failed %></div><% } else if (!data.prices.length) { %><div><small>No price at any processor.</small></div><% } -%>
<% for (const p of data.prices) { -%>
<div><small><%= title(ctx, p.processor) %></small> <% if (p.price) { %><code><%= p.price %></code><% } %><% if (p.price && !p.sells) { %> <small>(renewals only)</small><% } %>
<% if (p.ok) { %><%- ui.badge(p.name + (p.amount ? ' ' + money(p.amount, p.currency) : ''), 'ok') %><% } else { %><%- ui.badge('Wrong', 'bad') %> <%= p.message %><% } %></div>
<% } -%>
</div>
