<%
const { count, cut, date, link } = require('api'), L = require('./_private/logs'), ui = require('ui')
const { q, level, from, to, page, rows, superusers } = data
const host = ctx.req.event.request.host
const levels = [['', 'All levels'], ['0', 'Info and up'], ['4', 'Warnings and up'], ['8', 'Errors only']]
if (!levels.some(([value]) => value === level)) levels.push([level, `Level ${level} and up`])
const at = (t) => t.replace('T', ' ')
const anyTime = link(ctx, { from: '', to: '', page: '', until: '' })
const none = !rows.length && !data.problem && !q && !level && !from && !to && page === 1
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<link rel="stylesheet" href="<%= asset('/logs/logs.css') %>">
<% slot('actions', () => { -%>
<%- ui.button({ label: 'Log settings', icon: 'settings', href: '/_/logs/settings', 'data-panel': true }) %>
<%- ui.menu({ title: 'More' }, ui.button({ label: 'Delete all logs', icon: 'trash-2', danger: true, href: '/_/logs/delete', 'data-panel': 'small' })) %>
<% }) -%>
<% if (none) { -%>
<%- ui.empty({ title: 'No logs found.', icon: 'scroll-text', text: data.off ? 'The app keeps none: days to keep logs is 0.' : superusers ? 'Requests to the app and what it reports show up here.' : 'Requests by superusers are left out.' },
  superusers || data.off ? '' : ui.button({ label: 'Show those too', href: link(ctx, { superusers: '1' }) })) %>
<% } else { -%>
<%- ui.search({ value: q, label: 'Search the logs', placeholder: 'Search, or a filter such as data.status >= 400', clear: link(ctx, { q: '', page: '', until: '' }), 'data-words': 'log' },
  ui.select({ 'aria-label': 'Level', name: 'level', value: level, options: levels.map(([value, label]) => ({ value, label })) }),
  ui.filters({ on: [superusers, from, to].filter(Boolean).length },
    ui.select({ label: 'Requests by superusers', name: 'superusers', value: superusers ? '1' : '0', options: [{ value: '0', label: 'Left out' }, { value: '1', label: 'Included' }] }),
    ui.input({ label: 'From (UTC)', name: 'from', type: 'datetime-local', value: from }),
    ui.input({ label: 'To (UTC)', name: 'to', type: 'datetime-local', value: to })),
  ui.html(`<details class="menu recent" data-key="pbLogsSearchHistory" data-search="${data.problem ? '' : ui.escape(q)}" hidden><summary class="button icon-only" title="Recent searches" aria-label="Recent searches">${ui.icon('history')}</summary><div><ul></ul></div></details>`)) %>
<%- include('problem') %>
<% if (data.points.length) { %><div class="times"><%- ui.chart({ title: count(data.total, 'entry', 'entries') + '. Click a bar to see only its time.', points: data.points }) %></div><% } -%>
<% if (from || to) { -%>
<div class="bar span"><span><%= from && to ? `${at(from)} to ${at(to)}` : from ? 'Since ' + at(from) : 'Until ' + at(to) %> UTC</span>
<% if (data.before) { %><%- ui.button({ label: 'Earlier', icon: 'chevron-left', small: true, href: data.before }) %><% } -%>
<% if (data.after) { %><%- ui.button({ label: 'Later', icon: 'chevron-right', small: true, href: data.after }) %><% } -%>
<%- ui.button({ label: 'Show all times', small: true, href: anyTime }) %></div>
<% } -%>
<% if (rows.length) { -%>
<form action="/_/logs/download">
<%- ui.table({
  class: 'entries',
  select: { name: 'id', all: 'Select every entry on this page' },
  columns: ['Entry', 'Details', { label: 'Time (UTC)' }],
  rows: rows.map((log) => ({ id: log.id, cells: [
    [ui.html(`<span class="level${log.level >= 8 ? ' bad' : log.level >= 4 ? ' warn' : ''}">${ui.escape(L.short(log.level))}</span> `), ui.link(cut(log.message, 1000) || log.id, L.href(log), { 'data-panel': true, title: log.message })],
    L.preview(log, host),
    date(log.created),
  ] })),
}) %>
<%- ui.selected(ui.button({ label: 'Download as JSON', icon: 'download' })) %>
</form>
<% if (page > 1 || data.older) { -%>
<nav class="pager" aria-label="Pages of logs">
<% if (page > 1) { %><a href="<%= link(ctx, { page: '', until: '' }) %>">Newest</a><a href="<%= link(ctx, { page: page - 1 }) %>" rel="prev"><%- ui.icon('chevron-left') %>Newer</a><% } -%>
<% if (data.older) { %><a href="<%= data.older %>" rel="next">Older<%- ui.icon('chevron-right') %></a><% } -%>
</nav>
<% } -%>
<% } else if (!data.problem) { -%>
<%- ui.empty({ title: 'No logs found.', icon: 'scroll-text' }, page > 1 ? ui.button({ label: 'Go to the newest', href: link(ctx, { page: '', until: '' }) }) : '') %>
<% } -%>
<script src="<%= asset('/logs/logs.js') %>" defer></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<% } -%>
