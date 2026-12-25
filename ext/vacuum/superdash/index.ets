<% const { size } = require('api'), { own, status } = data, last = status.last -%>
<% if (own) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Database</th><th scope="col">Size</th><th scope="col">Free space in it</th></tr></thead>
<tbody>
<% for (const d of own.databases) { %><tr><th scope="row"><%= d.file %></th><td><%= size(d.size) %></td><td><%= size(d.free) %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<p><% if (status.next) { %>Next run: <%= status.next %>. <% } %><% if (!last) { %>Not run yet.<% } else if (last.error) { %><span class="wrong">The last run, <%= last.at %>, failed: <%= last.error %></span><% } else { %>Last run: <%= last.at %>, <%= size(last.saved) %> given back to the disk.<% if (last.skipped?.length) { %> Skipped (not enough free space to be worth it): <%= last.skipped.join(', ') %>.<% } } %></p>
<%- include('settings') %>
<% if (own) { -%>
<h2>Compact now</h2>
<p class="muted">Writes wait while it runs, and it needs free disk space about the size of the database.</p>
<form method="post"><button name="action" value="compact"<% if (own.running) { %> disabled<% } %>><%= own.running ? 'Compacting…' : 'Compact now' %></button></form>
<% } -%>
