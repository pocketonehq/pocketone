<% const { source, errors } = data -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<% if (source) { %><p class="muted">The new one gets the fields, rules and indexes of <%= source.name %>, and none of its records.<% if (source.type === 'auth' && source.oauth2.enabled) { %> OAuth2 sign-in is left off.<% } %></p><% } -%>
<form method="post" class="settings" data-unsaved>
<label for="name">Name</label>
<input id="name" name="name" value="<%= data.name %>" required autocomplete="off"<% if (errors.name) { %> aria-invalid="true" aria-describedby="name-error"<% } %>>
<% if (errors.name) { %><p class="wrong" id="name-error"><%= errors.name %></p><% } -%>
<p class="muted help">Letters, digits and _. It's in the address of its API.</p>
<% if (!source) { -%>
<fieldset class="group kind"><legend>Type</legend>
<% for (const [type, label] of [['base', 'Base: records of any kind'], ['auth', 'Auth: accounts that can sign in'], ['view', 'View: read only, from a SQL query']]) { -%>
<label class="check"><input type="radio" name="type" value="<%= type %>"<% if (data.type === type) { %> checked<% } %>> <%= label %></label>
<% } -%>
</fieldset>
<div class="for-view"><label for="query">Query</label>
<textarea id="query" name="query" class="code" data-code="sql" rows="6" spellcheck="false" data-words="sql" placeholder="SELECT id, title FROM posts"<% if (errors.viewQuery) { %> aria-invalid="true" aria-describedby="query-error"<% } %>>
<%= data.query %></textarea>
<% if (errors.viewQuery) { %><p class="wrong" id="query-error"><%= errors.viewQuery %></p><% } -%>
</div>
<label class="check for-table"><input type="checkbox" name="dates"<% if (data.dates) { %> checked<% } %>> Add created and updated dates</label>
<% } -%>
<div class="bar"><button class="primary">Add collection</button>
<% if (!source) { %><button class="for-view" name="action" value="try" data-stay formnovalidate>Try the query</button><% } %></div>
<% if (!source) { %><div class="for-view"><%- include('try') %></div><% } %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
