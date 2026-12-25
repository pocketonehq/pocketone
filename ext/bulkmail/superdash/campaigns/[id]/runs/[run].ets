<% const { run, rows, statuses, status } = data, { badge, bar, progress } = require('../../../_private/bits'), { count, date } = require('api') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<div id="status" data-live="<%= { sending: 4, scheduled: 30 }[run.status] %>">
<p><%- badge(run.status) %> <%- progress(run) %><% if (run.status_reason) { %>. <%= run.status_reason %><% } %></p>
<%- bar(run) %>
<p class="muted"><%= [run.scheduled_at && `Scheduled for ${date(run.scheduled_at)}`, run.started_at && `Started ${date(run.started_at)}`, run.finished_at && `Finished ${date(run.finished_at)}`].filter(Boolean).join(' · ') %></p>
</div>
<div class="bar"><h2>Recipients</h2>
<form><select name="status" aria-label="Status"><option value="">All statuses</option><% for (const s of statuses) { %><option<% if (s === status) { %> selected<% } %>><%= s %></option><% } %></select><button>Show</button></form></div>
<div id="recipients" data-live>
<% if (!rows.length) { -%>
<p class="muted"><%= status ? `No ${status} recipients.` : !run.started_at && ['scheduled', 'paused'].includes(run.status) ? 'Nobody yet: the audience is looked up when the run starts.' : 'Nobody queued.' %></p>
<% } else { -%>
<p class="muted"><%= count(data.total, 'recipient') %></p>
<div class="scroll"><table>
<thead><tr><th scope="col">Email</th><th scope="col">Status</th><th scope="col">Reason</th><th scope="col">Sent</th></tr></thead>
<tbody>
<% for (const s of rows) { -%>
<tr><td><%= s.email %></td><td><%- badge(s.status) %></td><td><%= s.reason %></td><td class="line"><%= date(s.sent_at) %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
