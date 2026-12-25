<%# The top of a mail template's tabs. %>
<% const { t } = data, { badge } = require('./bits'), { templateHref } = require('./mail') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<form method="post" class="bar" id="actions">
<%- badge(t.paused ? 'paused' : 'active') %>
<button name="action" value="<%= t.paused ? 'unpause' : 'pause' %>"><%= t.paused ? 'Unpause' : 'Pause' %></button>
<a class="button" href="<%= templateHref(t.id, 'delete') %>">Delete</a>
</form>
<% if (t.paused) { %><p class="done">Sends queue and wait until you unpause it.<% if (t.paused_reason) { %> <%= t.paused_reason %><% } %></p><% } -%>
<%- include('problem') %>
