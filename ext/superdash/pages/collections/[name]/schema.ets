<%
const R = require('../_private/records'), S = require('../_private/schema'), T = require('../_private/fieldtypes'), ui = require('ui')
const { c, coll, errors } = data, sorts = !c.view && !data.locked
const kind = (type) => ui.html(`<span class="kind-of">${ui.icon(T.typeIcon(type))}${ui.escape(T.typeLabel(type))}</span>`)
const box = { 'data-panel': 'small' }
slot('actions', () => { -%>
<% if (!c.view) { -%>
<div class="add-field"><%- ui.menu({ label: 'Add field', icon: 'plus', primary: true },
  ...Object.entries(T.types).map(([type, t]) => ui.button({ label: t.label, icon: t.icon, href: R.href(c, 'new-field') + '?type=' + type, 'data-panel': true }))) %></div>
<% } -%>
<%- ui.menu({ title: 'More' },
  coll.system ? '' : ui.button({ label: 'Rename', icon: 'pencil', href: R.href(c, 'rename'), ...box }),
  ui.button({ label: 'Duplicate', icon: 'copy-plus', href: '/_/collections/new-collection?from=' + c.id, 'data-panel': true }),
  ui.button({ label: 'See it as JSON', icon: 'braces', href: R.href(c, 'json'), 'data-panel': 'wide' }),
  c.view ? '' : ui.button({ label: 'Delete all records', icon: 'eraser', danger: true, href: R.href(c, 'delete-all'), ...box }),
  coll.system ? '' : ui.button({ label: 'Delete collection', icon: 'trash-2', danger: true, href: R.href(c, 'delete-collection'), ...box })) %>
<% }) -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<link rel="stylesheet" href="<%= asset('/collections/schema.css') %>">
<%- include('problem') %>
<% if (c.view) { -%>
<%- ui.lead("A view's records come from this query, and its fields from the query's columns.") %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- ui.textarea({ label: 'Query', name: 'query', id: 'query', value: data.query, code: 'sql', rows: 8, required: true, 'data-words': 'sql', error: errors.viewQuery }) %>
<%- include('try') %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Try the query', icon: 'play', name: 'action', value: 'try', 'data-stay': true })) %>
</form>
<h2>Fields</h2>
<% } -%>
<div class="fields">
<%- ui.table({
  columns: ['Name', 'Type', 'Options', ...(sorts ? [{ label: 'Order', unseen: true, end: true }] : [])],
  rows: coll.fields.map((f) => [
    c.view ? f.name : [ui.link(f.name, R.href(c, 'fields', f.id), { 'data-panel': true }), sorts ? ui.html(`<input type="hidden" form="order" name="field" value="${ui.escape(f.id)}">`) : ''],
    kind(f.type),
    T.summary(f, (id) => data.names[id] ?? id),
    ...(sorts ? [ui.html(`<span class="handle" title="Drag to change the order">${ui.icon('grip-vertical')}</span>`)] : []),
  ]),
  body: sorts ? { 'data-sort': 'field' } : undefined,
}) %>
</div>
<% if (sorts) { -%>
<form method="post" id="order" class="foot" data-save-order hidden><%- ui.buttons(ui.button({ label: 'Save the order', primary: true, name: 'action', value: 'order' }), ui.button({ label: 'Undo', href: R.href(c, 'schema') })) %></form>
<% } -%>
<% if (!c.view) { -%>
<section class="quiet-heading">
<%- ui.heading('Indexes', ui.button({ label: 'Add index', icon: 'plus', small: true, href: R.href(c, 'new-index'), 'data-panel': true })) %>
<%- ui.table({
  columns: ['Name', 'On', { label: 'Unique', unseen: true }],
  rows: coll.indexes.map((sql) => { const name = S.indexName(sql); return [ui.link(name, R.href(c, 'indexes', name), { 'data-panel': true }), ui.mono(S.indexOn(sql)), S.indexUnique(sql) ? ui.badge('Unique') : ''] }),
  empty: ui.html('<p>No indexes. One makes searching and sorting by its fields faster, and can keep two records from having the same value.</p>'),
}) %>
</section>
<% } -%>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<script src="<%= asset('/collections/sort.js') %>" defer></script>
<%- include('code') %>
