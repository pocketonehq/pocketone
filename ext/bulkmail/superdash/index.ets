<% const { about, badge, progress, schedule } = require('./_private/bits'), { campaignHref } = require('./_private/mail'), { count, date } = require('api'), ui = require('ui')
const { rows, total, page, last } = data
const add = (primary) => ui.form({ method: 'post' }, ui.button({ label: 'New campaign', icon: 'plus', primary }))
-%>
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { %><%- add(true) %><% }) -%>
<%- include('problem') %>
<div id="campaigns" data-live="<%= rows.some((c) => c.status === 'sending') ? 4 : '' %>">
<% if (total) { %><p><small><%= count(total, 'campaign') %></small></p><% } -%>
<%- ui.table({
  columns: ['Name', 'Status', 'Schedule', { label: 'Runs', numeric: true }, 'Sent so far', { label: 'Updated', nowrap: true }, { label: 'Delete', end: true, unseen: true }],
  rows: rows.map((c) => [
    [ui.link(c.name, campaignHref(c.id)), ui.html('<br>'), ui.muted(about(c))], badge(c.status || 'draft'), schedule(c), c.runs, progress(c), date(c.updated),
    c.status === 'sending' ? '' : ui.button({ icon: 'trash-2', small: true, href: campaignHref(c.id, 'delete'), title: 'Delete ' + c.name }),
  ]),
  empty: ui.empty({ title: 'No campaigns yet', icon: 'mail' }, add(false)),
}) %>
</div>
<%- ui.icons('trash-2') %>
<%- include('pager', { page, last }) %>
