<%- include('problem') %>
<p>Remove <strong><%= data.name %></strong>? Calls to <code><%= data.name %>/…</code> models stop working, and its key is deleted.</p>
<form method="post" class="bar"><button class="danger">Remove provider</button> <a class="button" href="/_/llm/providers">Cancel</a></form>
