<%- include('problem') %>
<% for (const g of data.groups) { -%>
<h2><%= g.label %></h2>
<form method="post" class="scroll"><table>
<thead><tr><th scope="col">Id</th><th scope="col">Schedule</th><th scope="col">Action</th></tr></thead>
<tbody>
<% for (const j of g.jobs) { -%>
<tr><th scope="row"><code><%= j.id %></code></th><td class="line"><code><%= j.expression %></code></td><td><button name="id" value="<%= j.id %>" aria-label="Run <%= j.id %> now">Run now</button></td></tr>
<% } -%>
</tbody></table></form>
<% } -%>
<% if (!data.groups.length) { %><p class="muted">No scheduled jobs.</p><% } -%>
<p class="muted">Jobs are added in code, with <a href="https://pocketone.dev/docs/reference/javascript/pocketbase#cronadd">JavaScript</a> or Go.</p>
