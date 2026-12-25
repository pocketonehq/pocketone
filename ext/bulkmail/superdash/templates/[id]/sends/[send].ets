<% const { send, t } = data, { date } = require('api'), { templateHref } = require('../../../_private/mail') -%>
<%- include('problem') %>
<p>Cancel <strong><%= t.name %></strong> to <strong><%= send.email %></strong>, due <%= date(send.due) %> UTC? They won't get it.</p>
<form method="post" class="bar"><button class="danger">Cancel the send</button> <a class="button" href="<%= templateHref(t.id, 'sends') %>">Back</a></form>
