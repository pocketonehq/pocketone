<% const { rows, statuses, status, t } = data, { badge } = require('../../_private/bits'), { templateHref } = require('../../_private/mail'), { count, date } = require('api'), ui = require('ui') -%>
<%- include('template') %>
<%- ui.toolbar(
  rows.length ? ui.muted(count(data.total, 'send')) : '', ui.spacer,
  ui.form({}, ui.select({ name: 'status', 'aria-label': 'Status', value: status, options: [{ value: '', label: 'All statuses' }, ...statuses] }), ui.button({ label: 'Show' }))) %>
<%- ui.table({
  columns: ['Email', 'Key', 'Status', 'Reason', { label: 'When', nowrap: true }, { label: 'Cancel', end: true, unseen: true }],
  rows: rows.map((s) => {
    const waits = s.status === 'held' || s.status === 'queued'
    return [s.email, s.key, badge(s.status), s.reason || s.error, waits ? 'Due ' + date(s.due) : date(s.sent_at || s.updated),
      waits ? ui.button({ label: 'Cancel', icon: 'x', small: true, href: templateHref(t.id, 'sends', s.id), 'aria-label': 'Cancel the send to ' + s.email }) : '']
  }),
  empty: status ? `No ${status} sends` : 'No sends yet',
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
