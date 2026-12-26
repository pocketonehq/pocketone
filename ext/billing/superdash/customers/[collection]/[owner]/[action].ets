<% const ui = require('ui'); const { action, c, it } = data -%>
<%- include('problem') %>
<p><strong><%= it.sku %></strong><% if (it.quantity > 1) { %> × <%= it.quantity %><% } %> of <strong><%= c.name %></strong><% if (it.externalId) { %> <small><%= it.externalId %></small><% } %></p>
<% for (const line of data.says) { %><p><%= line %></p>
<% } -%>
<% if (data.quantity !== undefined) { -%>
<form method="post" class="settings">
<%- ui.input({ label: 'New quantity', name: 'quantity', type: 'number', min: 1, step: 1, required: true, value: data.quantity }) %>
<%- ui.buttons(ui.button({ label: action.label, primary: !action.danger, danger: action.danger }), ui.button({ label: 'Back', href: data.back, 'data-back': true })) %>
</form>
<% } else { -%>
<%- ui.confirm({ label: action.label, danger: action.danger, cancel: data.back, cancelLabel: 'Back' }) %>
<% } -%>
