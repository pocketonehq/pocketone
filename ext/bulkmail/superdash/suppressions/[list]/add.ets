<%- include('problem') %>
<form method="post" class="settings">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary"><%= data.list.name === 'topics' ? 'Unsubscribe' : 'Add address' %></button></div>
</form>
