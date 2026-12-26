<% const ui = require('ui') -%>
<% slot('actions', () => { %><%- ui.menu({ title: 'More' }, ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: `/_/bulkmail/topics/${data.t.id}/delete`, 'data-panel': 'small' })) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
