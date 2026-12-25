<%# The form for one field: savefield.ts. %>
<%
const { c, coll, f, raw, errors } = data, ui = require('ui'), R = require('./records')
-%>
<%- include('problem') %>
<%- include('rename') %>
<form method="post" id="edit" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>"><input type="hidden" name="placed" value="<%= data.placed %>">
<p><%- ui.badge(require('./fieldtypes').typeLabel(f.type)) %><% if (f.system) { %> PocketBase needs this field, so it can't be renamed or deleted.<% } %></p>
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, autocomplete: 'off', readonly: f.system, error: errors.name,
  help: f.id && !f.system ? "Renaming it also changes this collection's rules and indexes. Apps, code and other collections' rules that use the old name need changing by hand." : '' }) %>
<% for (const o of data.options) { const id = 'option.' + o.name, v = raw[o.name], x = { label: o.label, name: id, help: o.help, error: errors[o.name] } -%>
<% if (o.kind === 'bool') { -%>
<%- ui.checkbox({ ...x, checked: !!v }) %>
<% } else if (o.kind === 'lines') { -%>
<%- ui.textarea({ ...x, value: v, rows: 3 }) %>
<% } else if (o.kind === 'collection') { -%>
<%- ui.select({ ...x, help: f.id ? 'This is set once. Add another field to point somewhere else.' : o.help, required: true, disabled: !!f.id, value: v, options: [{ value: '', label: '' }, ...data.collections.filter((t) => !t.view).map((t) => ({ value: t.id, label: t.name }))] }) %>
<% } else { -%>
<%- ui.input({ ...x, type: o.kind === 'date' ? 'datetime-local' : o.kind === 'text' ? 'text' : 'number', step: o.kind === 'text' ? undefined : o.kind === 'whole' ? 1 : 'any', value: v, autocomplete: 'off' }) %>
<% } -%>
<% if (o.more) { -%>
<details><summary><%= o.more.title %></summary>
<p><%= o.more.text %></p>
<ul>
<% for (const [code, means] of o.more.rows) { %><li><code><%= code %></code>: <%= means %></li>
<% } -%>
</ul>
<p><%= o.more.end %></p></details>
<% } -%>
<% if (o.usual) { %><div class="bar" data-add-to="<%= id %>" hidden>Add <% for (const [label, lines] of Object.entries(o.usual)) { %><%- ui.button({ label, small: true, type: 'button', 'data-lines': lines }) %> <% } %></div><% } -%>
<% } -%>
<%- ui.select({ label: 'Place', name: 'after', value: data.after ?? '', options: [{ value: '', label: 'First' }, ...coll.fields.filter((x) => x.id !== f.id).map((x) => ({ value: x.id, label: 'After ' + x.name }))] }) %>
<% if (data.lose) { %><%- ui.checkbox({ label: `Keep only the last one in ${data.lose === 1 ? 'that record' : `those ${data.lose} records`}. This can't be undone.`, name: 'lose', required: true, checked: data.agreed }) %><% } -%>
<%- ui.buttons(
  ui.button({ label: f.id ? 'Save' : 'Add field', primary: true }),
  f.id && !f.system && !data.locked ? ui.button({ label: 'Duplicate', icon: 'copy-plus', href: R.href(c, 'new-field') + '?from=' + encodeURIComponent(f.id) }) : '',
  f.id && !f.system ? ui.button({ label: 'Delete field', icon: 'trash-2', href: R.href(c, 'fields', f.id, 'delete') }) : '') %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/field.js') %>" defer></script>
