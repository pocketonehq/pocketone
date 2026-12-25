<% const { c, sure, values } = data -%>
<%- include('problem') %>
<% if (!data.skus.length) { -%>
<p>There are no SKUs to grant yet. <a href="/_/billing/skus/new">Add one</a>.</p>
<% } else if (sure) { -%>
<p>Give <strong><%= c.name %></strong> <strong><%= sure.name %></strong> × <%= values.quantity %> without a payment?</p>
<p><%= sure.gives ? `They get ${sure.gives} until you revoke it.` : 'This SKU grants nothing, so it only shows on their page.' %></p>
<% if (values.note) { %><p class="muted">Note: <%= values.note %></p><% } -%>
<form method="post" class="settings">
<% for (const f of data.fields) { %><input type="hidden" name="<%= f.key %>" value="<%= values[f.key] %>">
<% } -%>
<div class="bar"><button class="primary" name="step" value="grant">Grant</button> <button name="step" value="change">Change</button> <a class="button" href="<%= data.back %>">Cancel</a></div>
</form>
<% } else { -%>
<form method="post" class="settings">
<%- include('inputs', { fields: data.fields, values, errors: data.errors }) %>
<div class="bar"><button class="primary">Continue</button> <a class="button" href="<%= data.back %>">Cancel</a></div>
</form>
<% } -%>
