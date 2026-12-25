<% const t = data.token -%>
<%- include('problem') %>
<p>Revoke <strong><%= t.name || t.prefix %></strong> (<code><%= t.prefix %>…</code>, owned by <%= t.ownerEmail || t.owner %>)? Anything using it stops working. This can't be undone.</p>
<form method="post" class="bar"><button class="danger">Revoke token</button> <a class="button" href="/_/api-tokens/">Cancel</a></form>
