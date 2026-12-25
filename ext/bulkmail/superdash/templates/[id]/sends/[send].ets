<% const { send, t } = data, { date } = require('api'), { templateHref } = require('../../../_private/mail') -%>
<%- include('problem') %>
<p>Cancel <strong><%= t.name %></strong> to <strong><%= send.email %></strong>, due <%= date(send.due) %> UTC? They won't get it.</p>
<%- require('ui').confirm({ label: 'Cancel the send', danger: true, cancel: templateHref(t.id, 'sends'), cancelLabel: 'Back' }) %>
