<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<button class="primary">Make bucket</button>
</form>
