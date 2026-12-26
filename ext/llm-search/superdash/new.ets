<% const ui = require('ui') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Make bucket', primary: true }), ui.button({ label: 'Cancel', href: '/_/llm-search/', 'data-back': true })) %>
</form>
