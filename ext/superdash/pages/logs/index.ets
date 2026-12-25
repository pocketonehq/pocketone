<%
const { cut, date, link, num } = require('api'), L = require('./_private/logs'), ui = require('ui')
const { q, level, from, to, page, rows } = data
const host = ctx.req.event.request.host
const levels = [['', 'All'], ['0', 'INFO (0) and up'], ['4', 'WARN (4) and up'], ['8', 'ERROR (8) and up']]
if (!levels.some(([value]) => value === level)) levels.push([level, level + ' and up'])
const tone = (n) => (n >= 8 ? 'bad' : n >= 4 ? 'warn' : undefined)
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% slot('actions', () => { %><%- ui.button({ label: 'Log settings', icon: 'settings', href: '/_/logs/settings' }) %><% }) -%>
<%- ui.search({ value: q, label: 'Search the logs', placeholder: 'Search, or a filter such as level > 0 && data.status >= 400', 'data-words': 'log' },
  ui.select({ label: 'Level', name: 'level', value: level, options: levels.map(([value, label]) => ({ value, label })) }),
  ui.select({ label: 'Requests by superusers', name: 'superusers', value: data.superusers ? '1' : '0', options: [{ value: '0', label: 'Left out' }, { value: '1', label: 'Included' }] }),
  ui.input({ label: 'From (UTC)', name: 'from', type: 'datetime-local', value: from }),
  ui.input({ label: 'To (UTC)', name: 'to', type: 'datetime-local', value: to })) %>
<details class="recent" data-key="pbLogsSearchHistory" data-search="<%= data.problem ? '' : q %>" hidden><summary>Recent searches</summary><ul></ul></details>
<%- include('problem') %>
<% if (data.points.length) { %><%- ui.chart({ title: 'Logs over time (UTC). Click a bar to see only its time.', points: data.points }) %>
<p data-drag hidden><small>Drag across the chart to see only that time.</small></p><% } -%>
<%- ui.toolbar(
  data.problem ? '' : ui.muted('Total: ' + num(data.total)),
  data.before ? ui.button({ label: 'Earlier', icon: 'chevron-left', small: true, href: data.before }) : '',
  data.after ? ui.button({ label: 'Later', icon: 'chevron-right', small: true, href: data.after }) : '',
  from || to ? ui.button({ label: 'Show all times', small: true, href: link(ctx, { from: '', to: '', page: '', until: '' }) }) : '',
  q ? ui.button({ label: 'Clear search', small: true, href: link(ctx, { q: '', page: '', until: '' }) }) : '') %>
<% if (rows.length) { -%>
<form action="/_/logs/download">
<%- ui.table({
  select: { name: 'id', all: 'Select every entry on this page' },
  columns: ['Level', 'Message', { label: 'Created (UTC)', nowrap: true }],
  rows: rows.map((log) => ({ id: log.id, cells: [
    ui.badge(L.level(log.level), tone(log.level)),
    [ui.link(cut(log.message, 1000) || log.id, L.href(log)), ui.html('<br>'), ui.muted(L.preview(log, host).map((p) => `${p.key}: ${p.text}`).join(' · '))],
    date(log.created),
  ] })),
}) %>
<div class="foot">
<%- ui.toolbar(
  ui.button({ label: 'Download selected as JSON', icon: 'download', 'data-needs-tick': true }),
  ui.spacer,
  page > 1 || data.older ? ui.html('<nav aria-label="Pages of logs">' + ui.buttons(
    page > 1 ? ui.button({ label: 'Newest', href: link(ctx, { page: '', until: '' }) }) : '',
    page > 1 ? ui.button({ label: 'Newer', icon: 'chevron-left', href: link(ctx, { page: page - 1 }), rel: 'prev' }) : '',
    data.older ? ui.button({ label: 'Older', icon: 'chevron-right', href: data.older, rel: 'next' }) : '') + '</nav>') : '') %>
</div>
</form>
<% } else if (!data.problem) { -%>
<%- ui.empty({ title: 'No logs found.', icon: 'scroll-text' }, page > 1 ? ui.button({ label: 'Go to the newest', href: link(ctx, { page: '', until: '' }) }) : '') %>
<% } -%>
<script src="<%= asset('/logs/logs.js') %>" defer></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
