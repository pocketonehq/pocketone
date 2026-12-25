<%# The form for one field: savefield.ts. %>
<%
const { c, coll, f, raw, errors } = data
const about = (id, o) => [o.help && id + '-help', errors[o.name] && id + '-error'].filter(Boolean).join(' ')
-%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>"><input type="hidden" name="placed" value="<%= data.placed %>">
<p class="muted"><%= require('./fieldtypes').typeLabel(f.type) %><% if (f.system) { %>. PocketBase needs this field, so it can't be renamed or deleted.<% } %></p>
<label for="name">Name</label>
<input id="name" name="name" value="<%= data.name %>" required autocomplete="off"<% if (f.system) { %> readonly<% } %><% if (errors.name) { %> aria-invalid="true" aria-describedby="name-error"<% } %>>
<% if (errors.name) { %><p class="wrong" id="name-error"><%= errors.name %></p><% } -%>
<% if (f.id && !f.system) { %><p class="muted help">Renaming it also changes this collection's rules and indexes. Apps, code and other collections' rules that use the old name need changing by hand.</p><% } -%>
<% for (const o of data.options) { const id = 'option.' + o.name, v = raw[o.name], error = errors[o.name], by = about(id, o)
  const attrs = `id="${id}" name="${id}"` + (by ? ` aria-describedby="${by}"` : '') + (error ? ' aria-invalid="true"' : '') -%>
<% if (o.kind === 'bool') { -%>
<label class="check"><input type="checkbox" <%- attrs %><% if (v) { %> checked<% } %>> <%= o.label %></label>
<% } else { -%>
<label for="<%= id %>"><%= o.label %></label>
<% if (o.kind === 'lines') { -%>
<textarea <%- attrs %> rows="3">
<%= v %></textarea>
<% } else if (o.kind === 'collection') { -%>
<select <%- attrs %> required<% if (f.id) { %> disabled<% } %>><option value=""></option>
<% for (const to of data.collections.filter((x) => !x.view)) { %><option value="<%= to.id %>"<% if (v === to.id) { %> selected<% } %>><%= to.name %></option><% } %>
</select>
<% if (f.id) { %><p class="muted help">This is set once. Add another field to point somewhere else.</p><% } -%>
<% } else { -%>
<input type="<%= o.kind === 'date' ? 'datetime-local' : o.kind === 'text' ? 'text' : 'number' %>"<% if (o.kind !== 'text') { %> step="<%= o.kind === 'whole' ? 1 : 'any' %>"<% } %> <%- attrs %> value="<%= v %>" autocomplete="off">
<% } } -%>
<% if (o.help) { %><p class="muted help" id="<%= id %>-help"><%= o.help %></p><% } -%>
<% if (error) { %><p class="wrong" id="<%= id %>-error"><%= error %></p><% } -%>
<% } -%>
<label for="after">Place</label>
<select id="after" name="after"><option value="">First</option>
<% for (const x of coll.fields) { if (x.id === f.id) continue %><option value="<%= x.id %>"<% if (x.id === data.after) { %> selected<% } %>>After <%= x.name %></option><% } %>
</select>
<div class="bar"><button class="primary"><%= f.id ? 'Save' : 'Add field' %></button>
<% if (f.id && !f.system) { %><a class="button" href="<%= require('./records').href(c, 'fields', f.id, 'delete') %>">Delete field</a><% } %></div>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
