<%
const R = require('../_private/records'), ui = require('ui'), { num } = require('api')
const value = require('../_private/value')
const { c, rows, total, page, last, sort, link, search } = data
const lead = data.columns[0], off = data.all.length - data.columns.length
const from = (page - 1) * data.perPage + 1
const add = ui.button({ label: 'New record', icon: 'plus', primary: true, href: R.href(c, 'new'), 'data-panel': true })
const mono = (id) => ui.html(`<small class="id">${ui.escape(id)}</small>`)
// what opens the record; one without that value has the next best thing instead
const opens = (rec) => ui.link(R.cut(R.text(rec[lead.name])) || ui.muted(R.label(c, rec)), R.recordHref(c, rec.id), { 'data-panel': true })
const oneLine = ['date', 'autodate', 'number', 'bool', 'file']
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (!total && !search && !data.problem) { -%>
<%- ui.empty({ title: c.view ? 'This view finds no records now' : 'No records yet', icon: 'inbox' }, c.view ? '' : add) %>
<% } else { -%>
<% if (!c.view) slot('actions', () => { %><%- add %><% }) -%>
<div class="bar toolbar">
<%- ui.search({ value: search, label: 'Search ' + c.name, placeholder: "Search, or a filter such as created > '2026-01-01'", clear: link({ q: '' }), fields: { sort }, 'data-words': 'filter', 'data-collection': c.id },
  ui.html(`<details class="menu recent" data-collection="${c.id}" data-search="${data.problem ? '' : ui.escape(search)}" hidden><summary class="button icon-only" title="Recent searches" aria-label="Recent searches">${ui.icon('history')}</summary><div><ul></ul></div></details>`)) %>
<% if (data.all.length > 1) { -%>
<details class="menu filters columns"><summary class="button"><%- ui.icon('columns-3') %>Columns<% if (off) { %> <small><%= off %> hidden</small><% } %></summary><div>
<form method="post">
<div class="ticks"><% for (const f of data.all.slice(1)) { %><%- ui.checkbox({ label: f.name, name: 'column', id: 'column.' + f.name, value: f.name, checked: data.columns.includes(f) }) %>
<% } -%></div>
<%- ui.button({ label: 'Show these', primary: true, title: 'Kept in this browser' }) %>
</form></div></details>
<% } -%>
</div>
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %>
<% } else if (!total) { %><%- ui.empty({ title: 'No records match', icon: 'search-x' }) %><% } -%>
<% } -%>
<% if (rows.length) { -%>
<form class="records" action="<%= R.href(c, 'delete') %>">
<input type="hidden" name="back" value="<%= link({ page }) %>">
<%- ui.table({
  select: { name: 'id', all: 'Select every record on this page' },
  columns: data.columns.map((f) => {
    const at = sort.replace(/^-/, '') === f.name, down = at && sort[0] === '-'
    return { label: f.name, sort: at ? (down ? 'descending' : 'ascending') : '', href: link({ sort: at && !down ? '-' + f.name : f.name }), nowrap: f.name === 'id' || ['date', 'autodate', 'file'].includes(f.type), numeric: f.type === 'number' && f !== lead, clip: f.name !== 'id' && !oneLine.includes(f.type) }
  }),
  rows: rows.map((rec) => ({ id: rec.id, cells: data.columns.map((f) => (f === lead ? opens(rec) : f.name === 'id' ? mono(rec.id) : value({ ctx, c, f, rec }))) })),
}) %>
<div class="list-foot">
<%- ui.selected(
  ui.button({ label: 'Download as JSON', icon: 'download', formaction: R.href(c, 'download') }),
  c.view ? '' : ui.button({ label: 'Delete', icon: 'trash-2', 'data-delete-ticked': true })) %>
<p class="count"><%= total === 1 ? '1 record' : last > 1 ? `${num(from)} to ${num(from + rows.length - 1)} of ${num(total)} records` : `${num(total)} records` %></p>
<%- include('pager', { page, last, link, label: 'Pages of records' }) %>
</div>
</form>
<% } else if (page > 1) { -%>
<p><a href="<%= link({ page: 1 }) %>">Go to the first page</a></p>
<% } -%>
<%- ui.icons('x') %>
<script src="<%= asset('/collections/records.js') %>" defer></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
