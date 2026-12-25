<% const { badge, progress } = require('../../_private/bits'), { campaignHref } = require('../../_private/mail'), { date } = require('api') -%>
<%- include('campaign') %>
<div id="runs" data-live>
<% if (!data.rows.length) { %><p class="muted">Not sent yet.</p><% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Run</th><th scope="col">Status</th><th scope="col">Scheduled</th><th scope="col">Started</th><th scope="col">Finished</th><th scope="col">Progress</th></tr></thead>
<tbody>
<% for (const r of data.rows) { -%>
<tr><th scope="row"><a href="<%= campaignHref(data.c.id, 'runs', r.id) %>">Run <%= r.n %></a></th><td><%- badge(r.status) %><% if (r.status_reason) { %> <span class="muted"><%= r.status_reason %></span><% } %></td><td><%= date(r.scheduled_at) %></td><td><%= date(r.started_at) %></td><td><%= date(r.finished_at) %></td><td><%- progress(r) %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
