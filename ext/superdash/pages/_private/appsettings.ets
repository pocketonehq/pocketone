<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<div class="bar"><button class="primary">Save</button><%- locals.buttons ?? '' %></div>
</form>
<%- include('notices') %>
