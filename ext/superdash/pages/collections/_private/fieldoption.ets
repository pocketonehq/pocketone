<%# One option of a field: o, from fieldtypes.ts. %>
<%
const { f, raw, errors } = data, ui = require('ui')
const id = 'option.' + o.name, v = raw[o.name], x = { label: o.label, name: id, help: o.help, error: errors[o.name] }
-%>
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
