<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button><a class="button" href="/_/bulkmail/topics/<%= data.t.id %>/delete">Delete</a></div>
</form>
