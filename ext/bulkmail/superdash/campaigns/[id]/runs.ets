<% const { badge, progress } = require('../../_private/bits'), { campaignHref } = require('../../_private/mail'), { date } = require('api'), ui = require('ui') -%>
<%- include('campaign') %>
<div id="runs" data-live>
<%- ui.table({
  columns: ['Run', 'Status', { label: 'Scheduled', nowrap: true }, { label: 'Started', nowrap: true }, { label: 'Finished', nowrap: true }, 'Progress'],
  rows: data.rows.map((r) => [
    ui.link('Run ' + r.n, campaignHref(data.c.id, 'runs', r.id)),
    [badge(r.status), r.status_reason ? [' ', ui.muted(r.status_reason)] : ''],
    date(r.scheduled_at), date(r.started_at), date(r.finished_at), progress(r),
  ]),
  empty: ui.empty({ title: 'Not sent yet.', icon: 'send' }),
}) %>
</div>
<%- include('pager', { page: data.page, last: data.last }) %>
