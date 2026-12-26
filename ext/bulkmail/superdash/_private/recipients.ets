<%# A run's recipients: data from recipients.ts. bulkmail.js keeps them fresh while it sends. %>
<% const { run, rows, statuses, status, q } = data, { badge } = require('./bits'), { date } = require('api'), ui = require('ui')
const waits = !run.started_at && ['scheduled', 'paused'].includes(run.status)
-%>
<% if (rows.length || q || status) { -%>
<%- ui.heading('Recipients') %>
<%- ui.search({ value: q, label: 'Search the addresses', clear: '?' }, ui.select({ name: 'status', 'aria-label': 'Status', value: status, options: [{ value: '', label: 'Any status' }, ...statuses] })) %>
<% } -%>
<div id="recipients" data-live>
<%- ui.table({
  columns: ['Address', 'Status', { label: 'Sent', nowrap: true }],
  rows: rows.map((s) => [s.email, [badge(s.status), s.reason ? [ui.html('<br>'), ui.muted(s.reason)] : ''], date(s.sent_at)]),
  empty: q || status ? ui.empty({ title: 'Nothing matches.', icon: 'search-x' }) : waits ? ui.empty({ title: 'Not sent yet', text: 'The audience is looked up when it starts.', icon: 'calendar-clock' }) : ui.empty({ title: 'Nobody was in the audience.', icon: 'users' }),
}) %>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
