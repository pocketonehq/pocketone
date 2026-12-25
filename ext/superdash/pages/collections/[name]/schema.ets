<%
const R = require('../_private/records'), S = require('../_private/schema'), T = require('../_private/fieldtypes'), ui = require('ui')
const { c, coll, errors } = data, sorts = !c.view && !data.locked
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<%- include('rename') %>
<% if (c.view) { -%>
<p>A view's records come from a SQL query, and its fields from the query's columns.</p>
<% } -%>
<%- ui.heading('Fields',
  sorts ? ui.button({ label: 'Save the order', primary: true, form: 'order', name: 'action', value: 'order', 'data-save-order': true, hidden: true }) : '',
  c.view ? '' : ui.form({ action: R.href(c, 'new-field') },
    ui.select({ name: 'type', 'aria-label': 'Type of the new field', options: Object.entries(T.types).map(([value, t]) => ({ value, label: t.label })) }),
    ui.button({ label: 'Add field', icon: 'plus' }))) %>
<%- ui.table({
  columns: ['Name', 'Type', 'Options'],
  rows: coll.fields.map((f) => [
    [sorts ? ui.html(`<input type="hidden" form="order" name="field" value="${f.id}">`) : '', c.view ? f.name : ui.link(f.name, R.href(c, 'fields', f.id))],
    ui.badge(T.typeLabel(f.type)),
    T.summary(f, (id) => data.names[id] ?? id),
  ]),
  body: sorts ? { 'data-sort': 'field' } : undefined,
}) %>
<% if (!c.view) { -%>
<%- ui.heading('Indexes', ui.button({ label: 'Add index', icon: 'plus', href: R.href(c, 'new-index') })) %>
<%- ui.table({
  columns: ['Name', 'On', 'Unique'],
  rows: coll.indexes.map((sql) => { const name = S.indexName(sql); return [ui.link(name, R.href(c, 'indexes', name)), ui.mono(S.indexOn(sql)), S.indexUnique(sql) ? 'yes' : ''] }),
  empty: 'No indexes.',
}) %>
<% } -%>
<h2>Collection</h2>
<form method="post" id="edit" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, autocomplete: 'off', readonly: coll.system, error: errors.name,
  help: coll.system ? '' : "It's in the address of its API, so apps and code that use the old name stop working when you change it." }) %>
<% if (c.view) { -%>
<%- ui.textarea({ label: 'Query', name: 'query', id: 'query', value: data.query, code: 'sql', rows: 8, required: true, 'data-words': 'sql', error: errors.viewQuery }) %>
<% } -%>
<%- ui.buttons(
  !coll.system || c.view ? ui.button({ label: 'Save', primary: true }) : '',
  c.view ? ui.button({ label: 'Try the query', icon: 'play', name: 'action', value: 'try', 'data-stay': true }) : '') %>
<% if (c.view) { %><%- include('try') %><% } %>
</form>
<% if (sorts) { %><form method="post" id="order"></form><% } %>
<%- ui.buttons(
  ui.button({ label: 'Duplicate', icon: 'copy-plus', href: '/_/collections/new-collection?from=' + c.id }),
  c.view ? '' : ui.button({ label: 'Delete all records', icon: 'eraser', href: R.href(c, 'delete-all') }),
  coll.system ? '' : ui.button({ label: 'Delete collection', icon: 'trash-2', href: R.href(c, 'delete-collection') })) %>
<details><summary>As JSON</summary>
<%- ui.code(JSON.stringify(coll, null, 2), { lang: 'json', id: 'json' }) %>
</details>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<script src="<%= asset('/collections/sort.js') %>" defer></script>
<%- include('code') %>
