<% const ui = require('ui') -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Delete', icon: 'trash-2', href: `/_/bulkmail/topics/${data.t.id}/delete` }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: '/_/bulkmail/topics' })) %>
</form>
