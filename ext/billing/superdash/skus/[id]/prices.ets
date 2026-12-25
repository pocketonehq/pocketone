<% const { money, title } = require('billing') -%>
<div data-prices>
<% if (data.failed) { %><div class="wrong"><%= data.failed %></div><% } else if (!data.prices.length) { %><div class="muted">No price at any processor.</div><% } -%>
<% for (const p of data.prices) { -%>
<div><span class="muted"><%= title(ctx, p.processor) %></span> <%= p.price %><% if (p.price && !p.sells) { %> <span class="muted">(renewals only)</span><% } %>
<% if (p.ok) { %>✓ <%= p.name %><% if (p.amount) { %> <%= money(p.amount, p.currency) %><% } } else { %><span class="wrong">✗ <%= p.message %></span><% } %></div>
<% } -%>
</div>
