<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Add SKU</button></div>
</form>
