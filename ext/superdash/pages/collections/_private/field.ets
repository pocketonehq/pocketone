<%# The form for one field: savefield.ts. %>
<%
const { c, coll, f, raw, errors } = data, ui = require('ui'), R = require('./records'), T = require('./fieldtypes')
const main = data.options.filter((o) => o.main), more = data.options.filter((o) => !o.main)
const set = more.filter((o) => f.id && raw[o.name]).length
if (f.id && !f.system) slot('actions', () => { -%>
<%- ui.menu({ title: 'More' },
  data.locked ? '' : ui.button({ label: 'Duplicate', icon: 'copy-plus', href: R.href(c, 'fields', f.id, 'duplicate') }),
  ui.button({ label: 'Delete field', icon: 'trash-2', danger: true, href: R.href(c, 'fields', f.id, 'delete') })) %>
<% }) -%>
<link rel="stylesheet" href="<%= asset('/collections/schema.css') %>">
<p class="about-field"><%- ui.icon(T.typeIcon(f.type)) %><span><%= T.typeLabel(f.type) %><% if (f.system) { %>. PocketBase needs this field, so it can't be renamed or deleted.<% } %></span></p>
<%- include('problem') %>
<%- include('rename') %>
<form method="post" id="edit" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>"><input type="hidden" name="placed" value="<%= data.placed %>">
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, autofocus: !f.id, autocomplete: 'off', readonly: f.system, error: errors.name,
  help: f.id && !f.system ? "Renaming it also changes this collection's rules and indexes. Apps, code and other collections' rules that use the old name need changing by hand." : '' }) %>
<% for (const o of main) { %><%- include('fieldoption', { o }) %><% } -%>
<details<% if (more.some((o) => errors[o.name])) { %> open<% } %>><summary>More options<% if (set) { %> <span class="set-count"><%= set %> set</span><% } %></summary>
<% for (const o of more) { %><%- include('fieldoption', { o }) %><% } -%>
<%- ui.select({ label: 'Place', name: 'after', value: data.after ?? '', options: [{ value: '', label: 'First' }, ...coll.fields.filter((x) => x.id !== f.id).map((x) => ({ value: x.id, label: 'After ' + x.name }))] }) %>
</details>
<% if (data.lose) { %><%- ui.checkbox({ label: `Keep only the last one in ${data.lose === 1 ? 'that record' : `those ${data.lose} records`}. This can't be undone.`, name: 'lose', required: true, checked: data.agreed }) %><% } -%>
<%- ui.buttons(ui.button({ label: f.id ? 'Save' : 'Add field', primary: true })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/field.js') %>" defer></script>
