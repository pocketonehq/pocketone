<%- include('problem') %>
<p>Remove <strong><%= data.name %></strong>? Calls to <code><%= data.name %>/…</code> models stop working, and its key is deleted.</p>
<%- require('ui').confirm({ label: 'Remove provider', danger: true, cancel: '/_/llm/providers' }) %>
