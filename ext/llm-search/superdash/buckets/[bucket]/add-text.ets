<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('sure', { name: data.values.name }) %>
<button class="primary"><%= data.question ? 'Replace' : 'Add' %></button>
</form>
