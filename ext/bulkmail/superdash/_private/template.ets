<%# The top of a mail template's tabs. %>
<% const { t } = data, { badge } = require('./bits'), { templateHref } = require('./mail'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { -%>
<form method="post" id="actions">
<%- badge(t.paused ? 'paused' : 'active') %>
<% if (t.paused) { %><%- ui.button({ label: 'Unpause', icon: 'play', name: 'action', value: 'unpause' }) %><% } -%>
<%- ui.menu({ title: 'More' },
  t.paused ? '' : ui.button({ label: 'Pause', icon: 'pause', name: 'action', value: 'pause' }),
  ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: templateHref(t.id, 'delete'), 'data-panel': 'small' })) %>
</form>
<% }) -%>
<% if (t.paused) { %><%- ui.notice('warn', 'Sends queue and wait until you unpause it.', t.paused_reason ? ' ' + t.paused_reason : '') %><% } -%>
<%- include('problem') %>
