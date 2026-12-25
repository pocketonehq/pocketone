<% const { list, q, pick, picks, rows, from } = data, { count, date, link } = require('api'), { how, reasons } = require('../_private/lists')
const byTopic = list.name === 'topics', base = '/_/bulkmail/suppressions/' + list.name
-%>
<p><% if (byTopic) { %>These addresses unsubscribed from one topic, by its unsubscribe link or on their preferences page. They still get the other topics' mail, and transactional mail.<% } else { %>These addresses get no campaign mail at all, whatever the audience says. Bounced, complained and hand-added addresses don't get transactional mail either. Addresses that unsubscribed still do. Bounces, complaints and unsubscribes from everything are added automatically.<% } %></p>
<div class="bar">
<form role="search"><% if (byTopic) { %><input type="hidden" name="tab" value="topics"><% } %>
<input type="search" name="q" value="<%= q %>" placeholder="Search, or check a whole address" aria-label="Email">
<select name="<%= list.field %>" aria-label="<%= byTopic ? 'Topic' : 'Reason' %>"><option value=""><%= byTopic ? 'Every topic' : 'Every reason' %></option><% for (const [value, label] of picks) { %><option value="<%= value %>"<% if (value === pick) { %> selected<% } %>><%= label %></option><% } %></select>
<button>Search</button></form>
<a class="button" href="<%= base %>/export<%= link(ctx, { page: '', tab: '' }) %>">Export CSV</a>
<a class="button primary" href="<%= base %>/add"><%= byTopic ? 'Unsubscribe from a topic' : 'Add address' %></a>
</div>
<% if (data.checked) { %><p class="done" role="status"><%= data.checked %></p><% } -%>
<% if (!rows.length) { %><p class="muted"><%= q || pick ? 'Nothing matches.' : 'Nobody here yet.' %></p><% } else { -%>
<p class="muted"><%= count(data.total, 'address', 'addresses') %></p>
<div class="scroll"><table>
<thead><tr><th scope="col">Email</th><th scope="col"><%= byTopic ? 'Topic' : 'Reason' %></th><th scope="col">How</th><th scope="col">From campaign</th><th scope="col">When</th><th scope="col"><span class="unseen">Remove</span></th></tr></thead>
<tbody>
<% for (const r of rows) { const c = from[r.campaign] -%>
<tr><th scope="row"><a href="<%= base %>/<%= r.id %>"><%= r.email %></a></th><td><%= byTopic ? r.expand?.topic?.name : reasons[r.reason] ?? r.reason %></td><td><%= how(r.source) %></td>
<td><% if (c) { %><a href="<%= c.href %>"><%= c.name %></a><% if (c.template) { %> <span class="muted">(mail template)</span><% } %><% } else if (r.campaign) { %><span class="muted">Deleted</span><% } %></td>
<td class="line"><%= date(r.created) %></td><td><a href="<%= base %>/<%= r.id %>/remove" aria-label="<%= byTopic ? 'Subscribe' : 'Remove' %> <%= r.email %><%= byTopic ? ' again' : '' %>"><%= byTopic ? 'Subscribe again' : 'Remove' %></a></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<%- include('pager', { page: data.page, last: data.last }) %>
