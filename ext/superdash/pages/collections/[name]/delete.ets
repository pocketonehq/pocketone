<% const R = require('../_private/records'); const { c, rows } = data -%>
<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p><% } -%>
<% if (!rows.length) { -%>
<p>There's nothing selected to delete.</p>
<% } else { -%>
<% if (!data.problem) { %><p>Delete <%= rows.length === 1 ? 'this record' : `these ${rows.length} records` %> and any files? This can't be undone. Records that point to <%= rows.length === 1 ? 'it' : 'them' %> may be deleted too, when their relation is set to.</p><% } -%>
<ul>
<% for (const r of rows) { %><li><a href="<%= R.recordHref(c, r.id) %>"><%= r.label %></a><% if (r.label !== r.id) { %> <span class="muted"><%= r.id %></span><% } %><% if (r.why) { %>: <%= r.why %><% } %></li>
<% } -%>
</ul>
<% } -%>
<form method="post" class="bar"><% if (rows.length && !data.problem) { %><button class="danger">Delete <%= rows.length === 1 ? 'record' : `${rows.length} records` %></button><% } %>
<a class="button" href="<%= data.back %>"><%= rows.length && !data.problem ? 'Cancel' : `Back to ${c.name}` %></a></form>
