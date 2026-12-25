<p class="muted"><%= data.count %></p>
<% if (data.rows.length) { -%>
<div class="scroll"><table>
<thead><tr><% for (const c of data.columns) { %><th scope="col"><%= c %></th><% } %></tr></thead>
<tbody>
<% for (const row of data.rows) { -%>
<tr><% for (const c of row) { %><td><%= c %></td><% } %></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<p><strong>Working with records isn't built yet.</strong> This page will have:</p>
<ul>
<li>Search, filter and sort, and every page of records</li>
<% if (!data.view) { %><li>Add, edit, duplicate and delete records, with their files</li><% } %>
<% if (data.auth) { %><li>Sign in as one of these accounts</li><% } %>
</ul>
<p>For now, use <a href="/_classic/#/collections?collection=<%= data.name %>">the page in PocketBase's dashboard</a>.</p>
