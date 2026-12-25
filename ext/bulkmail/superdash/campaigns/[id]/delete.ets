<% const { c } = data, { count } = require('api'), { campaignHref } = require('../../_private/mail') -%>
<%- include('problem') %>
<% if (!data.problem) { %><p>Delete <strong><%= c.name %></strong>, its <%= count(data.runs, 'run') %> and the list of the <%= count(data.sends, 'recipient') %> they went to? This can't be undone.</p><% } -%>
<form method="post" class="bar"><% if (!data.problem) { %><button class="danger">Delete campaign</button><% } %>
<a class="button" href="<%= campaignHref(c.id) %>">Back</a></form>
