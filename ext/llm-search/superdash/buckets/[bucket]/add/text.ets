<% const { href } = require('buckets'), ui = require('ui') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('sure', { name: data.values.name }) %>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: data.question ? 'Replace' : 'Add text', primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name), 'data-back': true })) %>
</form>
