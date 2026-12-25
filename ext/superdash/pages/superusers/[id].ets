<% const { who, me } = data -%>
<% if (me) { %><p class="muted">This is the account you're signed in as.</p><% } -%>
<%- include('superuser', { button: 'Save' }) %>
<p class="muted">A new email or password signs <%= me ? 'you out everywhere but in this browser' : 'them out everywhere' %>.</p>
<form method="post" class="bar"><button name="action" value="signout">Sign out everywhere<% if (me) { %> else<% } %></button>
<a class="button" href="/_/superusers/<%= who.id %>/delete">Delete superuser</a>
<a href="/_/collections/_superusers/records/<%= who.id %>">Open the record</a></form>
