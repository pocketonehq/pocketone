<% const { rows, errors } = data, { num } = require('api') -%>
<p>Each campaign and mail template that isn't transactional has a topic. Its unsubscribe link removes the reader from that topic only. The footer's Settings link shows them the topics they've had mail about, in this order.</p>
<%- include('problem') %>
<% if (!rows.length) { %><p class="muted">No topics yet.</p><% } else { -%>
<form method="post"><div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Description</th><th scope="col">Used by</th><th scope="col">Unsubscribed</th><th scope="col">Order</th><th scope="col"><span class="unseen">Delete</span></th></tr></thead>
<tbody>
<% for (const [i, t] of rows.entries()) { -%>
<tr><th scope="row"><a href="/_/bulkmail/topics/<%= t.id %>"><%= t.name %></a></th><td><%= t.description %></td><td><%= num(t.used) %></td>
<td><a href="/_/bulkmail/suppressions?tab=topics&amp;topic=<%= t.id %>" aria-label="<%= num(t.gone) %> unsubscribed from <%= t.name %>"><%= num(t.gone) %></a></td>
<td class="line"><button name="up" value="<%= t.id %>" aria-label="Move <%= t.name %> up"<% if (!i) { %> disabled<% } %>>Up</button> <button name="down" value="<%= t.id %>" aria-label="Move <%= t.name %> down"<% if (i === rows.length - 1) { %> disabled<% } %>>Down</button></td>
<td><a href="/_/bulkmail/topics/<%= t.id %>/delete" aria-label="Delete <%= t.name %>">Delete</a></td></tr>
<% } -%>
</tbody></table></div></form>
<% } -%>
<h2>New topic</h2>
<form method="post" class="settings">
<%- include('inputs', { fields: [
  { key: 'name', label: 'Name', type: 'text', required: true, placeholder: 'New sponsors' },
  { key: 'description', label: 'Description', type: 'text', help: 'Readers see it on their preferences page.' },
], values: data, errors }) %>
<div class="bar"><button class="primary">Add topic</button></div>
</form>
