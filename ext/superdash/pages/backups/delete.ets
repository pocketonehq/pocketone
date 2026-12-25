<% const { size, date } = require('api'), ui = require('ui'), b = data.backup -%>
<%- include('problem') %>
<p>Delete the backup <strong><%= b.key %></strong> (<%= size(b.size) %>, <%= date(b.modified) %> UTC)? This can't be undone.</p>
<%- ui.confirm({ label: 'Delete backup', icon: 'trash-2', danger: true, cancel: '/_/backups/' }) %>
