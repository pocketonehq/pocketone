<%# The top of a campaign's tabs: its state and what can be done with it. bulkmail.js keeps both fresh while it sends. %>
<% const { c, waiting, results } = data, { badge } = require('./bits'), { campaignHref } = require('./mail'), ui = require('ui')
const to = (page) => campaignHref(c.id, page)
const act = (label, value, more) => ui.button({ label, name: 'action', value, ...more })
const ask = (label, page, more) => ui.button({ label, href: to(page), 'data-panel': 'small', ...more })
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { -%>
<form method="post" id="actions" data-live>
<%- badge(c.status) %>
<% if (c.status === 'sending' || c.status === 'scheduled') { %><%- act('Pause', 'pause', { icon: 'pause' }) %><% } -%>
<% if (waiting) { %><%- ask('Resume', 'send', { icon: 'play', primary: results }) %><% } else if (c.status === 'paused') { %><%- act('Resume', 'resume', { icon: 'play', primary: results }) %><% } -%>
<% if (c.status === 'done') { %><%- ask('Send to new matches', 'send', { icon: 'send' }) %><% } -%>
<% if (data.preview !== false) { %><%- ui.button({ label: 'Preview', icon: 'eye', href: to('preview'), 'data-panel': 'wide' }) %><% } -%>
<%- ui.menu({ title: 'More' },
  act('Duplicate', 'duplicate', { icon: 'copy-plus' }),
  ['sending', 'scheduled', 'paused'].includes(c.status) ? ask('Cancel campaign', 'cancel', { icon: 'ban' }) : '',
  c.status === 'sending' ? ui.button({ label: 'Delete', icon: 'trash-2', type: 'button', disabled: true, title: 'Pause or cancel it to delete it' }) : ask('Delete', 'delete', { icon: 'trash-2', danger: true })) %>
</form>
<% }) -%>
<%- ui.icons('send', 'pause', 'play', 'eye', 'ban', 'ellipsis', 'copy-plus', 'trash-2') %>
<%- include('problem') %>
<% if (data.locked && data.fields) { %><%- ui.notice('info', data.locked) %><% } -%>
