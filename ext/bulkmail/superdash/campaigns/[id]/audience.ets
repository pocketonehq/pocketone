<% const { fields, values, errors } = data, inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" class="settings audience" data-unsaved data-addresses="<%= JSON.stringify(data.addresses) %>">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- inputs('by') %>
<div class="for-filter"><%- inputs('collection', 'filter', 'email_field') %></div>
<div class="for-sql"><%- inputs('sql') %></div>
<div class="bar"><button class="primary">Save</button></div>
</fieldset>
<button name="action" value="count" data-stay>Count recipients</button>
<%- include('result') %>
</form>
