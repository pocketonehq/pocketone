<% const { count } = require('api'), ui = require('ui') -%>
<%- include('problem') %>
<% if (data.chunks) { %><p>Embed <%= count(data.chunks, 'chunk') %> again with <code><%= data.to %></code>? Your AI provider may charge for it. Search keeps working by keywords meanwhile.</p><% } -%>
<%- ui.confirm({ label: 'Use this model', cancel: '/_/llm-search/model', fields: { to: data.to } }) %>
