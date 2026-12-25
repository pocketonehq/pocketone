<% const { t } = data, { count } = require('api'), { templateHref } = require('../../_private/mail') -%>
<%- include('problem') %>
<p>Delete the mail template <strong><%= t.name %></strong> and the record of its <%= count(data.sends, 'send') %>? Code that sends it will fail. This can't be undone.</p>
<% if (data.waiting) { %><p><strong><%= count(data.waiting, 'send') %></strong> still waiting won't go out.</p><% } -%>
<form method="post" class="bar"><button class="danger">Delete mail template</button> <a class="button" href="<%= templateHref(t.id) %>">Back</a></form>
