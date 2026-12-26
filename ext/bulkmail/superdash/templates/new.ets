<% const { fields, values, errors } = data, ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('inputs', { fields: fields.slice(0, 1), values, errors }) %>
<%- include('topic', { fields, values, errors }) %>
<%- ui.buttons(ui.button({ label: 'Add mail template', primary: true })) %>
</form>
