<% const { count } = require('api') -%>
<%- include('problem') %>
<% if (!data.problem) { %><p>Delete the topic <strong><%= data.t.name %></strong> and the <%= count(data.gone, 'unsubscribe') %> from it? This can't be undone.</p><% } -%>
<%- require('ui').confirm({ label: data.problem ? undefined : 'Delete topic', icon: 'trash-2', danger: true, cancel: '/_/bulkmail/topics', cancelLabel: 'Back' }) %>
