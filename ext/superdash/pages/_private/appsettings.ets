<% const ui = require('ui') -%>
<%- include('problem') %>
<%- include('notices') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<div class="bar"><%- ui.button({ label: 'Save', primary: true }) %><%- locals.buttons ?? '' %></div>
</form>
