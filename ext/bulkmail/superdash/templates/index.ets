<% const { badge, topic } = require('../_private/bits'), { templateHref } = require('../_private/mail'), { count, date, num } = require('api'), { rows } = data -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<p>Mail templates are mail your code sends to whoever it names, when it names them: a welcome when an account is verified, a notice when a talk is accepted. They have no audience or schedule. Campaigns do.</p>
<%- include('problem') %>
<form method="post" class="bar"><span class="muted"><%= rows.length ? count(rows.length, 'mail template') : 'No mail templates yet' %></span> <button class="primary">New template</button></form>
<% if (rows.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Topic</th><th scope="col">Sends (7 days)</th><th scope="col">Status</th><th scope="col">Updated</th></tr></thead>
<tbody>
<% for (const t of rows) { -%>
<tr><th scope="row"><a href="<%= templateHref(t.id) %>"><%= t.name %></a></th><td><%- topic(t) %></td><td><%= num(t.sends) %></td><td><%- badge(t.paused ? 'paused' : 'active') %></td><td class="line"><%= date(t.updated) %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
