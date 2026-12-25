<%# The top of a campaign's tabs: its status and what can be done with it. bulkmail.js keeps both fresh while it sends. %>
<% const { c, waiting } = data, { bar, numbers, when } = require('./bits'), { campaignHref } = require('./mail'), ui = require('ui')
const to = (page) => campaignHref(c.id, page)
const later = c.status === 'draft' && c.scheduled_at && new Date(c.scheduled_at.replace(' ', 'T')) > new Date()
const act = (label, value, more) => ui.button({ label, name: 'action', value, ...more })
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { -%>
<form method="post" id="actions" data-live>
<% if (c.status === 'draft' || c.status === 'done') { %><%- ui.button({ label: later ? 'Schedule' : c.status === 'done' ? 'Send to new matches' : 'Send', icon: later ? 'calendar-clock' : 'send', primary: true, href: to('send') }) %><% } -%>
<% if (c.status === 'sending' || c.status === 'scheduled') { %><%- act('Pause', 'pause', { icon: 'pause' }) %><% } -%>
<% if (waiting) { %><%- ui.button({ label: 'Resume', icon: 'play', primary: true, href: to('send') }) %><% } else if (c.status === 'paused') { %><%- act('Resume', 'resume', { icon: 'play', primary: true }) %><% } -%>
<% if (['sending', 'scheduled', 'paused'].includes(c.status)) { %><%- ui.button({ label: 'Cancel campaign', icon: 'ban', href: to('cancel') }) %><% } -%>
<%- ui.menu({ label: 'More', icon: 'ellipsis' },
  act('Duplicate', 'duplicate', { icon: 'copy-plus' }),
  c.status === 'sending' ? ui.button({ label: 'Delete', icon: 'trash-2', type: 'button', disabled: true, title: 'Pause or cancel it to delete it' }) : ui.button({ label: 'Delete', icon: 'trash-2', href: to('delete') })) %>
</form>
<% }) -%>
<div id="status" data-live="<%= { sending: 4, scheduled: 30 }[c.status] %>">
<%- numbers(c, when(c)) %>
<%- bar(c) %>
<% if (c.status_reason) { %><%- ui.notice(c.status === 'paused' ? 'warn' : 'info', c.status_reason) %><% } -%>
</div>
<%- ui.icons('send', 'calendar-clock', 'pause', 'play', 'ban', 'ellipsis', 'copy-plus', 'trash-2') %>
<%- include('problem') %>
<% if (data.locked && data.fields) { %><%- ui.notice('info', data.locked) %><% } -%>
