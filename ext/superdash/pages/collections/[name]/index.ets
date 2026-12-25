<%
const R = require('../_private/records'), ui = require('ui'), { num } = require('api')
const value = require('../_private/value')
const { c, rows, total, page, last, sort, link, search } = data
const first = (page - 1) * data.perPage + 1
const off = data.all.length - data.columns.length
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% slot('actions', () => { -%>
<% if (!c.view) { %><%- ui.button({ label: 'New record', icon: 'plus', primary: true, href: R.href(c, 'new') }) %><% } %>
<%- ui.button({ label: 'API preview', icon: 'braces', href: '/_/api-preview/' + c.name }) %>
<% }) -%>
<%- ui.toolbar(ui.search({ value: search, label: 'Search ' + c.name, placeholder: "Search, or a filter such as created > '2026-01-01'", clear: link({ q: '' }), fields: { sort }, 'data-words': 'filter', 'data-collection': c.id })) %>
<div class="list-options">
<% if (data.all.length > 1) { -%>
<details class="columns"><summary>Columns<% if (off) { %> (<%= off %> hidden)<% } %></summary>
<form method="post"><div>
<% for (const f of data.all) { if (f.name === 'id') continue %><%- ui.checkbox({ label: f.name, name: 'column', id: 'column.' + f.name, value: f.name, checked: data.columns.includes(f) }) %>
<% } -%>
</div><%- ui.buttons(ui.button({ label: 'Show these' }), ui.html('<small>Only in this browser.</small>')) %></form></details>
<% } -%>
<details class="recent" data-collection="<%= c.id %>" data-search="<%= data.problem ? '' : search %>" hidden><summary>Recent searches</summary><ul></ul></details>
</div>
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %>
<% } else if (total) { -%>
<p><small><%= total === 1 ? '1 record' : last > 1 ? `${num(first)} to ${num(first + rows.length - 1)} of ${num(total)} records` : `${num(total)} records` %></small></p>
<% } else { -%>
<%- ui.empty({ title: search ? 'No records match' : 'No records', icon: search ? 'search-x' : 'inbox' }, !search && !c.view ? ui.button({ label: 'New record', icon: 'plus', href: R.href(c, 'new') }) : '') %>
<% } -%>
<% if (rows.length) { -%>
<form action="<%= R.href(c, 'delete') %>">
<input type="hidden" name="back" value="<%= link({ page }) %>">
<%- ui.table({
  select: { name: 'id', all: 'Select every record on this page' },
  columns: data.columns.map((f) => {
    const at = sort.replace(/^-/, '') === f.name, down = at && sort[0] === '-'
    return { label: f.name, sort: at ? (down ? 'descending' : 'ascending') : '', href: link({ sort: at && !down ? '-' + f.name : f.name }), nowrap: f.name === 'id' || ['date', 'autodate', 'file'].includes(f.type), numeric: f.type === 'number', clip: f.name !== 'id' && !['date', 'autodate', 'number', 'bool', 'file'].includes(f.type) }
  }),
  rows: rows.map((rec) => ({ id: rec.id, cells: data.columns.map((f) => (f.name === 'id' ? ui.link(rec.id, R.recordHref(c, rec.id)) : value({ ctx, c, f, rec }))) })),
}) %>
<div class="foot">
<%- ui.toolbar(
  c.view ? '' : ui.button({ label: 'Delete selected', 'data-needs-tick': true }),
  ui.button({ label: 'Download selected as JSON', 'data-needs-tick': true, formaction: R.href(c, 'download') }),
  ui.spacer, ui.html(include('pager', { page, last, link, label: 'Pages of records' }))) %>
</div>
</form>
<% } else if (page > 1) { -%>
<p><a href="<%= link({ page: 1 }) %>">Go to the first page</a></p>
<% } -%>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
