<% const { href } = require('buckets') -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<button class="primary">Save</button>
</form>
<p class="bar"><a class="button" href="<%= href(data.b.name, 'delete') %>">Delete bucket</a></p>
