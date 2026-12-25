<% const R = require('../_private/records'), ui = require('ui'); const { c, rows } = data, asks = rows.length && !data.problem -%>
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<% if (!rows.length) { -%>
<p>There's nothing selected to delete.</p>
<% } else { -%>
<% if (!data.problem) { %><p>Delete <%= rows.length === 1 ? 'this record' : `these ${rows.length} records` %> and any files? This can't be undone. Records that point to <%= rows.length === 1 ? 'it' : 'them' %> may be deleted too, when their relation is set to.</p><% } -%>
<ul>
<% for (const r of rows) { %><li><a href="<%= R.recordHref(c, r.id) %>"><%= r.label %></a><% if (r.label !== r.id) { %> <small><%= r.id %></small><% } %><% if (r.why) { %>: <%= r.why %><% } %></li>
<% } -%>
</ul>
<% } -%>
<%- ui.confirm({ label: asks ? 'Delete ' + (rows.length === 1 ? 'record' : `${rows.length} records`) : undefined, danger: true, cancel: data.back, cancelLabel: asks ? 'Cancel' : `Back to ${c.name}` }) %>
