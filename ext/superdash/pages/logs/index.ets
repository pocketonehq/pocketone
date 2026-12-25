<%
const { cut, date, link, num } = require('api'), L = require('./_private/logs')
const { q, level, from, to, page, rows } = data
const host = ctx.req.event.request.host
const levels = [['', 'All'], ['0', 'INFO (0) and up'], ['4', 'WARN (4) and up'], ['8', 'ERROR (8) and up']]
if (!levels.some(([value]) => value === level)) levels.push([level, level + ' and up'])
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<form role="search">
<div class="bar">
<input type="search" name="q" value="<%= q %>" placeholder="Search, or a filter such as level > 0 && data.status >= 400" aria-label="Search the logs" data-words="log">
<button>Search</button> <a class="button" href="/_/logs/settings">Log settings</a>
</div>
<div class="choices">
<div><label for="level">Level</label><select id="level" name="level">
<% for (const [value, label] of levels) { %><option value="<%= value %>"<% if (value === level) { %> selected<% } %>><%= label %></option><% } %>
</select></div>
<div><label for="superusers">Requests by superusers</label><select id="superusers" name="superusers"><option value="0">Left out</option><option value="1"<% if (data.superusers) { %> selected<% } %>>Included</option></select></div>
<div><label for="from">From (UTC)</label><input type="datetime-local" id="from" name="from" value="<%= from %>"></div>
<div><label for="to">To (UTC)</label><input type="datetime-local" id="to" name="to" value="<%= to %>"></div>
</div>
</form>
<details class="recent" data-key="pbLogsSearchHistory" data-search="<%= data.problem ? '' : q %>" hidden><summary>Recent searches</summary><ul></ul></details>
<%- include('problem') %>
<% if (data.points.length) { %><%- require('chart')({ title: 'Logs over time (UTC). Click a bar to see only its time.', points: data.points }) %>
<p class="muted help" data-drag hidden>Drag across the chart to see only that time.</p><% } -%>
<div class="bar">
<% if (!data.problem) { %><span class="muted">Total: <%= num(data.total) %></span><% } %>
<% if (data.before) { %><a href="<%= data.before %>">Earlier</a><% } %>
<% if (data.after) { %><a href="<%= data.after %>">Later</a><% } %>
<% if (from || to) { %><a href="<%= link(ctx, { from: '', to: '', page: '', until: '' }) %>">Show all times</a><% } %>
<% if (q) { %><a href="<%= link(ctx, { q: '', page: '', until: '' }) %>">Clear search</a><% } %>
</div>
<% if (rows.length) { -%>
<form action="/_/logs/download">
<div class="scroll"><table>
<thead><tr><th class="tick"><input type="checkbox" data-all aria-label="Select every entry on this page"></th><th scope="col">Level</th><th scope="col">Message</th><th scope="col">Created (UTC)</th></tr></thead>
<tbody>
<% for (const log of rows) { -%>
<tr><td class="tick"><input type="checkbox" name="id" value="<%= log.id %>" aria-label="Select <%= log.id %>"></td>
<td class="line<% if (log.level >= 8) { %> wrong<% } %>"><%= L.level(log.level) %></td>
<td><a href="<%= L.href(log) %>"><%= cut(log.message, 1000) || log.id %></a>
<div class="muted help"><% L.preview(log, host).forEach((p, i) => { %><% if (i) { %> · <% } %><span<% if (p.key === 'error') { %> class="wrong"<% } %>><%= p.key %>: <%= p.text %></span><% }) %></div></td>
<td class="line"><%= date(log.created) %></td></tr>
<% } -%>
</tbody></table></div>
<div class="bar foot"><button data-needs-tick>Download selected as JSON</button>
<% if (page > 1 || data.older) { -%>
<nav class="pager" aria-label="Pages of logs">
<% if (page > 1) { %><a href="<%= link(ctx, { page: '', until: '' }) %>">Newest</a> <a href="<%= link(ctx, { page: page - 1 }) %>" rel="prev">Newer</a><% } %>
<% if (data.older) { %><a href="<%= data.older %>" rel="next">Older</a><% } %>
</nav>
<% } -%>
</div>
</form>
<% } else if (!data.problem) { -%>
<p class="muted">No logs found.</p>
<% if (page > 1) { %><p><a href="<%= link(ctx, { page: '', until: '' }) %>">Go to the newest</a></p><% } -%>
<% } -%>
<script src="<%= asset('/logs/logs.js') %>" defer></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
