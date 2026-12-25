<% const { who, me } = data -%>
<%- include('problem') %>
<%- include('signout', { name: who.email, me }) %>
<form method="post" class="bar"><button class="danger">Sign out everywhere<% if (me) { %> else<% } %></button> <a class="button" href="/_/superusers/<%= who.id %>">Cancel</a></form>
