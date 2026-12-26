<% const { source, errors } = data, ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<% if (source) { %><p class="lead">The new one gets the fields, rules and indexes of <%= source.name %>, and none of its records.<% if (source.type === 'auth' && source.oauth2.enabled) { %> OAuth2 sign-in is left off.<% } %></p><% } -%>
<form method="post" class="adding" data-unsaved>
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, autocomplete: 'off', error: errors.name, help: "Letters, digits and _. It's in the address of its API." }) %>
<% if (!source) { -%>
<%- ui.radios({ label: 'Type', name: 'type', value: data.type, class: 'group kind', options: [
  { value: 'base', label: 'Base: records of any kind' }, { value: 'auth', label: 'Auth: accounts that can sign in' }, { value: 'view', label: 'View: read only, from a SQL query' }] }) %>
<div class="for-view">
<%- ui.textarea({ label: 'Query', name: 'query', value: data.query, code: 'sql', rows: 6, 'data-words': 'sql', placeholder: 'SELECT id, title FROM posts', error: errors.viewQuery }) %>
</div>
<div class="for-table"><%- ui.checkbox({ label: 'Add created and updated dates', name: 'dates', checked: data.dates }) %></div>
<% } -%>
<% if (!source) { %><div class="for-view"><%- include('try') %></div><% } %>
<%- ui.buttons(
  ui.button({ label: 'Add collection', primary: true }),
  source ? '' : ui.button({ label: 'Try the query', icon: 'play', class: 'button for-view', name: 'action', value: 'try', 'data-stay': true, formnovalidate: true })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
