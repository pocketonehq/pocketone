<% const { count } = require('api') -%>
<%- include('problem') %>
<% if (data.chunks) { %><p>Embed <%= count(data.chunks, 'chunk') %> again with <code><%= data.to %></code>? Your AI provider may charge for it. Search keeps working by keywords meanwhile.</p><% } -%>
<form method="post" class="bar"><input type="hidden" name="to" value="<%= data.to %>">
<button class="primary">Use this model</button> <a class="button" href="/_/llm-search/model">Cancel</a></form>
