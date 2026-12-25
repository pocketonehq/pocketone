<% const { size, date } = require('api'), { href } = require('./_private/backups') -%>
<%- include('problem') %>
<div class="bar">
<% if (data.running) { %><span role="status" data-busy>A backup or restore is running. This page reloads when it's done.</span>
<% } else { %><a class="button primary" href="/_/backups/new">New backup</a><% } %>
<a class="button" href="/_/backups/upload">Upload a backup</a>
<a class="button" href="/_/backups/settings">Schedule and storage</a>
</div>
<% if (data.rows.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Size</th><th scope="col">Date (UTC)</th><th scope="col">Actions</th></tr></thead>
<tbody>
<% for (const b of data.rows) { -%>
<tr><th scope="row"><%= b.key %></th><td class="line"><%= size(b.size) %></td><td class="line"><%= date(b.modified) %></td>
<td class="line"><a href="<%= href('download', b.key) %>" aria-label="Download <%= b.key %>">Download</a> · <a href="<%= href('restore', b.key) %>" aria-label="Restore <%= b.key %>">Restore</a> · <a href="<%= href('delete', b.key) %>" aria-label="Delete <%= b.key %>">Delete</a></td></tr>
<% } -%>
</tbody></table></div>
<% } else if (!data.problem) { -%>
<p class="muted">No backups yet.</p>
<% } -%>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
