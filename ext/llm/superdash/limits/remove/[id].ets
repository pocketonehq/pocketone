<%- include('problem') %>
<p>Remove the limit <strong><%= data.words %></strong>?</p>
<%- require('ui').confirm({ label: 'Remove limit', danger: true, cancel: '/_/llm/limits' }) %>
