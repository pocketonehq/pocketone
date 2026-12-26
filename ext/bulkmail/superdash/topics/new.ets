<% const { errors } = data, ui = require('ui') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, placeholder: 'New sponsors', error: errors.name }) %>
<%- ui.input({ label: 'Description', name: 'description', value: data.description, help: 'Readers see it where they choose their topics.', error: errors.description }) %>
<%- ui.buttons(ui.button({ label: 'Add topic', primary: true })) %>
</form>
