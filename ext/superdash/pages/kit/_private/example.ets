<%# The examples that are a template's own HTML: the same text as in examples.ts. %>
<% const ui = require('ui') -%>
<% if (name === 'Form sections') { -%>
<fieldset><legend>Sender</legend>
<%- ui.input({ label: 'Name', name: 'senderName', value: 'Acme' }) %>
<%- ui.input({ label: 'Address', name: 'senderAddress', type: 'email', value: 'hello@example.com' }) %>
</fieldset>
<% } else if (name === "include('pager')") { -%>
<%- include('pager', { page: 2, last: 9 }) %>
<% } -%>
