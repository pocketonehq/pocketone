<%- include('problem') %>
<% if (data.restoring) { -%>
<%- include('restoring') %>
<% } else { -%>
<% if (data.at) { -%>
<p>Restore the database to <strong><%= data.when %></strong>? The app restarts, and changes made after that are replaced: records, collections, settings and accounts. Uploaded files stay as they are.</p>
<% } -%>
<form method="post" class="bar"><% if (data.at) { %><button class="danger">Restore</button><% } %> <a class="button" href="<%= data.back %>"><%= data.at ? 'Cancel' : 'Back' %></a></form>
<% } -%>
