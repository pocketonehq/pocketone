<% const { badge, minute, got } = require('../../_private/bits'), { campaignHref } = require('../../_private/mail'), ui = require('ui') -%>
<%- include('campaign') %>
<% if (data.run) { -%>
<%- include('progress', { of: data.c }) %>
<%- include('recipients') %>
<% } else if (data.draft && !data.all.length) { -%>
<%- ui.empty({ title: 'Not sent yet', icon: 'send' }) %>
<% } else { -%>
<%- include('progress', { of: data.c }) %>
<div id="runs" data-live>
<%- ui.table({
  columns: ['Run', 'Status', 'When', { label: 'Sent', numeric: true }],
  rows: data.all.map((r) => [
    ui.link('Run ' + r.n, campaignHref(data.c.id, 'runs', r.id), { 'data-panel': 'wide' }),
    [badge(r.status), r.status_reason ? [ui.html('<br>'), ui.muted(r.status_reason)] : ''],
    r.finished_at ? 'Finished ' + minute(r.finished_at) : r.started_at ? 'Started ' + minute(r.started_at) : r.scheduled_at ? 'Goes out ' + minute(r.scheduled_at) : '',
    got(r),
  ]),
  empty: ui.empty({ title: 'Not sent yet', icon: 'send' }),
}) %>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } -%>
