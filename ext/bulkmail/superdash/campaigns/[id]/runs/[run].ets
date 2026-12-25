<% const { run, rows, statuses, status } = data, { badge, bar, numbers } = require('../../../_private/bits'), { count, date } = require('api'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<div id="status" data-live="<%= { sending: 4, scheduled: 30 }[run.status] %>">
<%- numbers(run) %>
<%- bar(run) %>
<% if (run.status_reason) { %><%- ui.notice(run.status === 'paused' ? 'warn' : 'info', run.status_reason) %><% } -%>
<p><small><%= [run.scheduled_at && `Scheduled for ${date(run.scheduled_at)}`, run.started_at && `Started ${date(run.started_at)}`, run.finished_at && `Finished ${date(run.finished_at)}`].filter(Boolean).join(' · ') %></small></p>
</div>
<%- ui.heading('Recipients', ui.form({}, ui.select({ name: 'status', 'aria-label': 'Status', value: status, options: [{ value: '', label: 'All statuses' }, ...statuses] }), ui.button({ label: 'Show' }))) %>
<div id="recipients" data-live>
<% if (rows.length) { %><p><small><%= count(data.total, 'recipient') %></small></p><% } -%>
<%- ui.table({
  columns: ['Email', 'Status', 'Reason', { label: 'Sent', nowrap: true }],
  rows: rows.map((s) => [s.email, badge(s.status), s.reason, date(s.sent_at)]),
  empty: status ? `No ${status} recipients.` : !run.started_at && ['scheduled', 'paused'].includes(run.status) ? 'Nobody yet: the audience is looked up when the run starts.' : 'Nobody queued.',
}) %>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
