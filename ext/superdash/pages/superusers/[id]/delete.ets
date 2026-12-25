<% const { who, me } = data -%>
<%- include('problem') %>
<p>Delete the superuser <strong><%= who.email %></strong>? This can't be undone.<% if (me) { %> This is the account you're signed in as, so you'll be signed out.<% } %></p>
<form method="post" class="bar"><button class="danger">Delete superuser</button> <a class="button" href="/_/superusers/<%= who.id %>">Cancel</a></form>
