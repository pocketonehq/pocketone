<% const ui = require('ui'); const { c, sure, values } = data -%>
<%- include('problem') %>
<% if (!data.skus.length) { -%>
<%- ui.empty({ title: 'There are no SKUs to grant yet.', icon: 'package' }, ui.button({ label: 'Add one', icon: 'plus', href: '/_/billing/skus/new' })) %>
<% } else if (sure) { -%>
<p>Give <strong><%= c.name %></strong> <strong><%= sure.name %></strong> × <%= values.quantity %> without a payment?</p>
<p><%= sure.gives ? `They get ${sure.gives} until you revoke it.` : 'This SKU grants nothing, so it only shows on their page.' %></p>
<% if (values.note) { %><p><small>Note: <%= values.note %></small></p><% } -%>
<form method="post">
<% for (const f of data.fields) { %><input type="hidden" name="<%= f.key %>" value="<%= values[f.key] %>">
<% } -%>
<%- ui.buttons(ui.button({ label: 'Grant', primary: true, name: 'step', value: 'grant' }), ui.button({ label: 'Change', name: 'step', value: 'change' }), ui.button({ label: 'Cancel', href: data.back })) %>
</form>
<% } else { -%>
<form method="post" class="settings">
<%- include('inputs', { fields: data.fields, values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Continue', primary: true }), ui.button({ label: 'Cancel', href: data.back })) %>
</form>
<% } -%>
