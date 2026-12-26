<%- include('problem') %>
<p>Remove <code><%= data.line %></code>? These accounts lose what it lets them use, unless another permission gives it.</p>
<%- require('ui').confirm({ label: 'Remove permission', icon: 'trash-2', danger: true, cancel: '/_/access/', fields: { was: data.was } }) %>
