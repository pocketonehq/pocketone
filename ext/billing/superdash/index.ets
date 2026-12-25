<% const { num } = require('api'); const { checkout, processors } = data.procs -%>
<% if (!processors.length) { -%>
<p class="err">No payment processor is installed. Manual grants work. To sell, add a processor extension (Stripe, Paddle, Creem) to this app's build.</p>
<% } else { -%>
<p>Payment processors: <% processors.forEach((p, i) => { %><%= i ? '; ' : '' %><strong><%= p.title || p.name %></strong><%= p.name === checkout ? ', takes checkouts' : '' %><%= p.sandbox ? ', test mode' : '' %><% if (!p.configured) { %>, <span class="wrong">not set up</span><% } %><% }) %>. <a href="/_/billing/settings">Settings</a></p>
<% } -%>
<div class="tiles">
<% for (const t of data.totals) { %><div class="tile"><strong><%= num(t.n) %></strong><a href="/_/billing/customers?status=<%= t.status %>"><%= t.label %></a></div>
<% } -%>
</div>
<h2>Latest changes</h2>
<%- include('items', { rows: data.items }) %>
<h2>Webhook errors</h2>
<%- include('events', { rows: data.events, none: 'None lately.' }) %>
