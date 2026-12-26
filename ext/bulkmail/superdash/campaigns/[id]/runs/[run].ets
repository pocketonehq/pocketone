<% const { run } = data, { badge } = require('../../../_private/bits') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<% slot('actions', () => { %><span id="state" data-live><%- badge(run.status) %></span><% }) -%>
<%- include('progress', { of: run }) %>
<%- include('recipients') %>
