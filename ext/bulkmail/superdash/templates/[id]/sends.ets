<% const { rows, statuses, status, q, t } = data, { badge, minute } = require('../../_private/bits'), { templateHref } = require('../../_private/mail'), ui = require('ui') -%>
<%- include('template') %>
<% if (rows.length || q || status) { -%>
<%- ui.search({ value: q, placeholder: 'Search the addresses and keys', clear: '?' }, ui.select({ name: 'status', 'aria-label': 'Status', value: status, options: [{ value: '', label: 'Any status' }, ...statuses] })) %>
<% } -%>
<%- ui.table({
  columns: ['Address', 'Status', { label: 'When', nowrap: true }, { label: 'Cancel', end: true, unseen: true }],
  rows: rows.map((s) => {
    const waits = s.status === 'held' || s.status === 'queued', why = s.reason || s.error
    return [[s.email, ui.html('<br>'), ui.muted('Key ', s.key)], [badge(s.status), why ? [ui.html('<br>'), ui.muted(why)] : ''], waits ? 'Goes out ' + minute(s.due) : minute(s.sent_at || s.updated),
      waits ? ui.button({ label: 'Cancel', icon: 'x', small: true, href: templateHref(t.id, 'sends', s.id), 'data-panel': 'small', 'aria-label': 'Cancel the send to ' + s.email }) : '']
  }),
  empty: q || status ? ui.empty({ title: 'Nothing matches.', icon: 'search-x' }) : ui.empty({ title: 'No sends yet', text: 'Everyone your code sends it to is listed here.', icon: 'send' }),
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
