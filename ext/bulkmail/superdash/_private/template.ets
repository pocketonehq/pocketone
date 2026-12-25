<%# The top of a mail template's tabs. %>
<% const { t } = data, { badge } = require('./bits'), { templateHref } = require('./mail'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<% slot('actions', () => { -%>
<form method="post" id="actions">
<%- badge(t.paused ? 'paused' : 'active') %>
<%- ui.button({ label: t.paused ? 'Unpause' : 'Pause', icon: t.paused ? 'play' : 'pause', name: 'action', value: t.paused ? 'unpause' : 'pause' }) %>
<%- ui.button({ label: 'Delete', icon: 'trash-2', href: templateHref(t.id, 'delete') }) %>
</form>
<% }) -%>
<% if (t.paused) { %><%- ui.notice('warn', 'Sends queue and wait until you unpause it.', t.paused_reason ? ' ' + t.paused_reason : '') %><% } -%>
<%- include('problem') %>
