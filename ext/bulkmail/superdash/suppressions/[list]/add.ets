<% const ui = require('ui') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: data.list.name === 'topics' ? 'Unsubscribe' : 'Add address', primary: true })) %>
</form>
