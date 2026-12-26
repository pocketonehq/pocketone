<%
const R = require('./records'), ui = require('ui')
const { c, rows, along, one, problem } = data, asks = rows.length && !problem, single = rows.length === 1
const files = c.fields.some((f) => f.type === 'file')
-%>
<% if (problem) { %><%- ui.notice('bad', problem) %><% } -%>
<% if (!rows.length) { -%>
<p>There's nothing selected to delete.</p>
<% } else if (asks) { -%>
<p>Delete <% if (single) { %><strong><%= rows[0].label %></strong><% } else { %>these <%= rows.length %> records<% } %><% if (files) { %> and <%= single ? 'its' : 'their' %> files<% } %>? This can't be undone.<% if (along.length) { %> Records in <%= along.join(', ') %> that point to <%= single ? 'it' : 'them' %> may be deleted too.<% } %></p>
<% } -%>
<% if (rows.length > 1 || problem) { -%>
<ul class="doomed">
<% for (const r of rows) { %><li><a href="<%= R.recordHref(c, r.id) %>"><%= r.label %></a><% if (r.why) { %>: <%= r.why %><% } %></li>
<% } -%>
</ul>
<% } -%>
<%- include('ask', { label: asks ? (single ? 'Delete record' : `Delete ${rows.length} records`) : undefined, danger: true, cancel: data.cancel, cancelLabel: asks ? 'Cancel' : 'Back', closes: !one }) %>
