<% const { who, me } = data, ui = require('ui') -%>
<%- include('problem') %>
<p>Delete the superuser <strong><%= who.email %></strong>? This can't be undone.<% if (me) { %> This is the account you're signed in as, so you'll be signed out.<% } %></p>
<%- ui.confirm({ label: 'Delete superuser', icon: 'trash-2', danger: true, cancel: '/_/superusers/' + who.id }) %>
