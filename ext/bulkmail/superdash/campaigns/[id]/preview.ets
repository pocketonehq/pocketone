<% const { campaignHref } = require('../../_private/mail') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<%- include('problem') %>
<% if (data.message) { -%>
<%- include('message', { message: data.message, href: campaignHref(data.c.id, 'message'), note: 'As the first recipient would get it.' }) %>
<form method="post">
<%- include('test', { to: data.to, mine: data.mine }) %>
</form>
<% } -%>
