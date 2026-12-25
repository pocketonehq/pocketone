<% const { action, c, it } = data -%>
<%- include('problem') %>
<p><strong><%= it.sku %></strong> × <%= it.quantity %> for <strong><%= c.name %></strong><% if (it.externalId) { %> <span class="muted"><%= it.externalId %></span><% } %></p>
<% for (const line of data.says) { %><p><%= line %></p>
<% } -%>
<form method="post" class="settings">
<% if (data.quantity !== undefined) { %><label for="quantity">New quantity</label>
<input id="quantity" name="quantity" type="number" min="1" step="1" required value="<%= data.quantity %>">
<% } -%>
<div class="bar"><button class="<%= action.danger ? 'danger' : 'primary' %>"><%= action.label %></button> <a class="button" href="<%= data.back %>">Back</a></div>
</form>
