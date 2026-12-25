<% const { rows, statuses, status, t } = data, { badge } = require('../../_private/bits'), { templateHref } = require('../../_private/mail'), { count, date } = require('api') -%>
<%- include('template') %>
<form class="bar"><span class="muted"><%= rows.length ? count(data.total, 'send') : status ? `No ${status} sends` : 'No sends yet' %></span>
<select name="status" aria-label="Status"><option value="">All statuses</option><% for (const s of statuses) { %><option<% if (s === status) { %> selected<% } %>><%= s %></option><% } %></select><button>Show</button></form>
<% if (rows.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Email</th><th scope="col">Key</th><th scope="col">Status</th><th scope="col">Reason</th><th scope="col">When</th><th scope="col"><span class="unseen">Cancel</span></th></tr></thead>
<tbody>
<% for (const s of rows) { const waits = s.status === 'held' || s.status === 'queued' -%>
<tr><td><%= s.email %></td><td><%= s.key %></td><td><%- badge(s.status) %></td><td><%= s.reason || s.error %></td><td class="line"><%= waits ? 'Due ' + date(s.due) : date(s.sent_at || s.updated) %></td>
<td><% if (waits) { %><a href="<%= templateHref(t.id, 'sends', s.id) %>" aria-label="Cancel the send to <%= s.email %>">Cancel</a><% } %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<%- include('pager', { page: data.page, last: data.last }) %>
