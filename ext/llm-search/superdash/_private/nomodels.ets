<%# What's missing while there's no model to choose: list (models.ts), what (embedding or text), then (what waits for one). %>
<% if (!list.models.length) { -%>
<div class="err">
<% if (list.error) { -%>
<p>The <%= what %> models couldn't be listed: <%= list.error %>.</p>
<% } else if (list.failed.length) { -%>
<p>There are no <%= what %> models to choose from now. <%= then %></p>
<%- include('failures', { list }) %>
<% } else { -%>
<p>There are no <%= what %> models to choose from yet. Add an AI provider that has them. <%= then %></p>
<% if (list.setupUrl) { %><a class="button" href="<%= list.setupUrl %>">Add a provider</a><% } -%>
<% } -%>
</div>
<% } -%>
