<%
const R = require('../_private/records'), S = require('../_private/schema'), T = require('../_private/fieldtypes')
const { c, coll, errors } = data
-%>
<%- include('problem') %>
<% if (c.view) { -%>
<p class="muted">A view's records come from a SQL query, and its fields from the query's columns.</p>
<% } -%>
<div class="bar"><h2>Fields</h2>
<% if (!c.view) { -%>
<form action="<%= R.href(c, 'new-field') %>"><select name="type" aria-label="Type of the new field">
<% for (const [type, t] of Object.entries(T.types)) { %><option value="<%= type %>"><%= t.label %></option><% } %>
</select><button>Add field</button></form>
<% } -%>
</div>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Type</th><th scope="col">Options</th></tr></thead>
<tbody>
<% for (const f of coll.fields) { -%>
<tr><td><% if (c.view) { %><%= f.name %><% } else { %><a href="<%= R.href(c, 'fields', f.id) %>"><%= f.name %></a><% } %></td><td class="line"><%= T.typeLabel(f.type) %></td><td><%= T.summary(f, (id) => data.names[id] ?? id) %></td></tr>
<% } -%>
</tbody></table></div>
<% if (!c.view) { -%>
<div class="bar"><h2>Indexes</h2><a class="button" href="<%= R.href(c, 'new-index') %>">Add index</a></div>
<% if (coll.indexes.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">On</th><th scope="col">Unique</th></tr></thead>
<tbody>
<% for (const sql of coll.indexes) { const name = S.indexName(sql) -%>
<tr><td><a href="<%= R.href(c, 'indexes', name) %>"><%= name %></a></td><td><code><%= S.indexOn(sql) %></code></td><td><%= S.indexUnique(sql) ? 'yes' : '' %></td></tr>
<% } -%>
</tbody></table></div>
<% } else { %><p class="muted">No indexes.</p><% } -%>
<% } -%>
<h2>Collection</h2>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<label for="name">Name</label>
<input id="name" name="name" value="<%= data.name %>" required autocomplete="off"<% if (coll.system) { %> readonly<% } %><% if (errors.name) { %> aria-invalid="true" aria-describedby="name-error"<% } %>>
<% if (errors.name) { %><p class="wrong" id="name-error"><%= errors.name %></p><% } -%>
<% if (!coll.system) { %><p class="muted help">It's in the address of its API, so apps and code that use the old name stop working when you change it.</p><% } -%>
<% if (c.view) { -%>
<label for="query">Query</label>
<textarea id="query" name="query" class="code" rows="8" required spellcheck="false"<% if (errors.viewQuery) { %> aria-invalid="true" aria-describedby="query-error"<% } %>>
<%= data.query %></textarea>
<% if (errors.viewQuery) { %><p class="wrong" id="query-error"><%= errors.viewQuery %></p><% } -%>
<% } -%>
<% if (!coll.system || c.view) { %><button class="primary">Save</button><% } %>
</form>
<div class="bar">
<a class="button" href="/_/collections/new-collection?from=<%= c.id %>">Duplicate</a>
<% if (!c.view) { %><a class="button" href="<%= R.href(c, 'delete-all') %>">Delete all records</a><% } %>
<% if (!coll.system) { %><a class="button" href="<%= R.href(c, 'delete-collection') %>">Delete collection</a><% } %>
</div>
<% if (c.auth) { %><p class="muted">Sign-in options and email templates aren't here yet. Change them in <a href="/_classic/#/collections">PocketBase's dashboard</a>.</p><% } -%>
<script src="<%= asset('/collections/records.js') %>"></script>
