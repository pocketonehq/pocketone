<% const { badge, progress, schedule, topic } = require('./_private/bits'), { campaignHref } = require('./_private/mail'), { count, date } = require('api')
const { rows, total, page, last } = data
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<%- include('problem') %>
<form method="post" class="bar"><span class="muted"><%= total ? count(total, 'campaign') : 'No campaigns yet' %></span> <button class="primary">New campaign</button></form>
<div id="campaigns" data-live="<%= rows.some((c) => c.status === 'sending') ? 4 : '' %>">
<% if (rows.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Topic</th><th scope="col">Status</th><th scope="col">Schedule</th><th scope="col">Runs</th><th scope="col">Sent so far</th><th scope="col">Updated</th><th scope="col"><span class="unseen">Delete</span></th></tr></thead>
<tbody>
<% for (const c of rows) { -%>
<tr><th scope="row"><a href="<%= campaignHref(c.id) %>"><%= c.name %></a></th><td><%- topic(c) %></td><td><%- badge(c.status || 'draft') %></td><td><%- schedule(c) %></td><td><%= c.runs %></td><td><%- progress(c) %></td><td class="line"><%= date(c.updated) %></td>
<td><% if (c.status !== 'sending') { %><a href="<%= campaignHref(c.id, 'delete') %>" aria-label="Delete <%= c.name %>">Delete</a><% } %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
</div>
<%- include('pager', { page, last }) %>
