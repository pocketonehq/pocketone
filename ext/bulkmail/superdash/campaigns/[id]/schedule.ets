<% const { fields, values, errors } = data, inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" class="settings schedule" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- inputs('scheduled_at', 'repeat_days') %>
<div class="for-repeat"><%- inputs('repeat_until') %></div>
<%- inputs('rate_per_sec') %>
<div class="bar"><button class="primary">Save</button></div>
</fieldset>
</form>
