<% const t = data.token -%>
<%- include('problem') %>
<p>Revoke <strong><%= t.name || t.prefix %></strong> (<code><%= t.prefix %>…</code>, owned by <%= t.ownerEmail || t.owner %>)? Anything using it stops working. This can't be undone.</p>
<%- require('ui').confirm({ label: 'Revoke token', icon: 'trash-2', danger: true, cancel: '/_/api-tokens/' }) %>
