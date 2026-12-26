<% const { about, badge, got, when } = require('./_private/bits'), { home } = require('./_private/campaign'), { campaignHref } = require('./_private/mail'), ui = require('ui')
const { rows, page, last } = data
const add = (primary) => ui.button({ label: 'New campaign', icon: 'plus', primary, href: '/_/bulkmail/campaigns/new', 'data-panel': true })
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { %><% if (rows.length) { %><%- add(true) %><% } %><% }) -%>
<div id="campaigns" data-live="<%= rows.some((c) => c.status === 'sending') ? 4 : '' %>">
<%- ui.table({
  columns: ['Campaign', 'Status', { label: 'Sent', numeric: true }, { label: 'When', nowrap: true }, { label: 'More', end: true, unseen: true }],
  rows: rows.map((c) => [
    [ui.link(c.name, home(c)), ui.html('<br>'), ui.muted(about(c))], badge(c.status), got(c), when(c),
    ui.menu({ title: 'More for ' + c.name },
      ui.form({ method: 'post', action: campaignHref(c.id) }, ui.button({ label: 'Duplicate', icon: 'copy-plus', name: 'action', value: 'duplicate' })),
      c.status === 'sending' ? '' : ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: campaignHref(c.id, 'delete'), 'data-panel': 'small' })),
  ]),
  empty: ui.empty({ title: 'No campaigns yet', text: 'A campaign is one message to many people, such as a newsletter.', icon: 'mail' }, add(true)),
}) %>
</div>
<%- ui.icons('trash-2', 'copy-plus', 'ellipsis') %>
<%- include('pager', { page, last }) %>
