<% if (!data.locked) { %><p class="bar"><a class="button primary" href="/_/collections/new-collection">New collection</a></p><% } %>
<% for (const { heading, rows } of data.groups) { if (!rows.length) continue -%>
<% if (heading) { %><h2><%= heading %></h2><% } %>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Type</th></tr></thead>
<tbody>
<% for (const c of rows) { -%>
<tr><td><a href="/_/collections/<%= c.name %>"><%= c.name %></a></td><td><%= c.type %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
