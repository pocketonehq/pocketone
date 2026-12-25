<% const { count } = require('api') -%>
<%- include('problem') %>
<% if (!data.problem) { %><p>Delete the topic <strong><%= data.t.name %></strong> and the <%= count(data.gone, 'unsubscribe') %> from it? This can't be undone.</p><% } -%>
<form method="post" class="bar"><% if (!data.problem) { %><button class="danger">Delete topic</button><% } %>
<a class="button" href="/_/bulkmail/topics">Back</a></form>
