<% const { size, date } = require('api'), b = data.backup -%>
<%- include('problem') %>
<p>Delete the backup <strong><%= b.key %></strong> (<%= size(b.size) %>, <%= date(b.modified) %> UTC)? This can't be undone.</p>
<form method="post" class="bar"><button class="danger">Delete backup</button> <a class="button" href="/_/backups/">Cancel</a></form>
